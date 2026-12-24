#!/usr/bin/env python3
"""Find the llama-server settings of a mixture-of-experts model that fit on the GPU and measure their speed.

Usage (on voxel): python3 ~/.local/share/ia-bench/speed.py <model> [<model>…]
With a trial copy of ia: IA_BIN=~/ia-trial/ia python3 ~/.local/share/ia-bench/speed.py <model>
For every model it tries fixed layers and the MoE cache, from most to least VRAM, and keeps of each the first
settings that survive two agent-like turns at 128K with a ~10K prompt and enough free VRAM. The results go to
~/models/bench/speed/ (speed.md, speed.json and best.json). It changes nothing else, and starts ia-server again.
"""
import json
import os
import signal
import subprocess
import sys
import time
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
INSTALLED_IA = os.path.expanduser("~/.local/bin/ia")
IA = os.path.expanduser(os.environ.get("IA_BIN", INSTALLED_IA))
OUT = os.path.expanduser("~/models/bench/speed")
PORT = int(os.environ.get("SPEED_PORT", "8099"))
BASE = "http://127.0.0.1:%d" % PORT
MIN_FREE_MIB = 450
LOGS = os.path.join(OUT, "logs")


def static(*layers):
    return [{"IA_CPU_MOE": str(n)} for n in layers]


def cache(share, *sizes):
    extra = " --moe-cache-cpu-share %s" % share if share else ""
    return [{"IA_CPU_MOE": "99", "IA_ARGS": "--moe-cache-mib %d%s" % (m, extra)} for m in sizes]


SIZES = (3600, 3200, 2800, 2400, 2000, 1600, 1200)
PLAN = {"static": static(*range(24, 49, 2)), "cache": cache(None, *SIZES), "cache+cpu": cache("1.0", *SIZES)}


def up():
    try:
        return urllib.request.urlopen(BASE + "/health", timeout=3).status == 200
    except Exception:
        return False


def gpu():
    out = subprocess.run(["nvidia-smi", "--query-gpu=memory.used,memory.total", "--format=csv,noheader,nounits"],
                         capture_output=True, text=True).stdout.splitlines()[0]
    used, total = (int(x) for x in out.split(","))
    return used, total


def meminfo():
    info = {}
    for line in open("/proc/meminfo"):
        k, v = line.split(":", 1)
        info[k] = int(v.split()[0]) // 1024
    return info["MemAvailable"], info["SwapTotal"] - info["SwapFree"]


def ask(messages, max_tokens):
    body = json.dumps({"messages": messages, "max_tokens": max_tokens}).encode()
    req = urllib.request.Request(BASE + "/v1/chat/completions", body, {"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=900) as r:
        data = json.load(r)
    return data["choices"][0]["message"], data["timings"]


def stop(proc):
    try:
        os.killpg(proc.pid, signal.SIGTERM)
    except ProcessLookupError:
        pass
    try:
        proc.wait(20)
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGKILL)
        proc.wait()
    for _ in range(20):
        if not up():
            return
        time.sleep(0.5)
    sys.exit("Another server is answering on port %d: close it and run this again." % PORT)


def measure(model, env, log_path):
    """Return (result, reason): the measurements, or None and why these settings do not work."""
    full = {k: v for k, v in os.environ.items() if not k.startswith("IA_")}
    full.update(env, IA_PORT=str(PORT), IA_YES="1")
    swap0 = meminfo()[1]
    with open(log_path, "w") as log:
        proc = subprocess.Popen(["bash", IA, "serve", model], stdout=log, stderr=subprocess.STDOUT, env=full,
                                start_new_session=True)
        try:
            t0 = last = time.time()
            while not up():
                if proc.poll() is not None:
                    return None, "did not start"
                if time.time() - t0 > 3 * 3600:
                    return None, "timeout"
                if time.time() - last > 60:
                    last = time.time()
                    print("      … %d s (downloading or loading, see %s)" % (last - t0, log_path), flush=True)
                time.sleep(1)
            code = open(os.path.join(HERE, "speed.txt"), encoding="utf-8").read()
            talk = [{"role": "system", "content": "You are a coding agent."},
                    {"role": "user", "content": code + "\n\nList three concrete bugs or risks in this file, with fixes."}]
            msg, first = ask(talk, 600)
            answer = msg.get("content") or "The error handling hides failures."
            talk += [{"role": "assistant", "content": answer},
                     {"role": "user", "content": "Now write a Python LRU cache with a TTL and unit tests."}]
            _, second = ask(talk, 800)
            used, total = gpu()
            ram, swap = meminfo()
        except Exception as e:
            return None, "failed while answering: %r" % e
        finally:
            stop(proc)
    drafted = (first.get("draft_n") or 0) + (second.get("draft_n") or 0)
    accepted = (first.get("draft_n_accepted") or 0) + (second.get("draft_n_accepted") or 0)
    res = {"env": env, "prompt_n": first["prompt_n"], "prompt_tok_s": round(first["prompt_per_second"], 1),
           "gen_tok_s": round(second["predicted_per_second"], 1), "gen_first": round(first["predicted_per_second"], 1),
           "reread_n": second["prompt_n"], "gpu_used": used, "gpu_free": total - used, "ram_available": ram,
           "swap_added": swap - swap0, "draft": round(100 * accepted / drafted) if drafted else None}
    # A typical agent turn: 2000 new prompt tokens and 500 generated
    res["turn_s"] = round(2000 / res["prompt_tok_s"] + 500 / res["gen_tok_s"], 1)
    if res["gpu_free"] < MIN_FREE_MIB:
        return None, "only %d MiB of VRAM left" % res["gpu_free"]
    return res, ""


def save(results):
    with open(os.path.join(OUT, "speed.json"), "w") as f:
        json.dump(results, f, indent=2)
    best = {}
    for model, strategies in results.items():
        ok = [r for r in strategies.values() if r]
        if ok:
            best[model] = min(ok, key=lambda r: r["turn_s"])["env"]
    with open(os.path.join(OUT, "best.json"), "w") as f:
        json.dump(best, f, indent=2)
    rows = ["| model | strategy | settings | prompt tok/s | gen tok/s | s/turn | reread tokens | VRAM free | RAM available | swap added | MTP |",
            "|---|---|---|---|---|---|---|---|---|---|---|"]
    for model, strategies in results.items():
        for name, r in strategies.items():
            if not r:
                rows.append("| %s | %s | does not work | – | – | – | – | – | – | – | – |" % (model, name))
                continue
            mark = " **←**" if best.get(model) == r["env"] else ""
            rows.append("| %s | %s%s | %s | %s (%d) | %s | %s | %d | %d | %d | %d | %s |" % (
                model, name, mark, " ".join("%s=%s" % kv for kv in r["env"].items()), r["prompt_tok_s"], r["prompt_n"],
                r["gen_tok_s"], r["turn_s"], r["reread_n"], r["gpu_free"], r["ram_available"], r["swap_added"],
                "%d%%" % r["draft"] if r["draft"] is not None else "–"))
    text = "\n".join(rows) + "\n"
    with open(os.path.join(OUT, "speed.md"), "w") as f:
        f.write(text)
    return text


def main():
    models = sys.argv[1:]
    if not models or models[0].startswith("-"):
        sys.exit(__doc__)
    if up():
        sys.exit("Port %d is busy: close that server first (pgrep -a llama-server)." % PORT)
    os.makedirs(LOGS, exist_ok=True)
    path = os.path.join(OUT, "speed.json")
    results = json.load(open(path)) if os.path.exists(path) else {}
    subprocess.run(["bash", IA, "stop"], stdout=subprocess.DEVNULL)
    try:
        for model in models:
            results[model] = {}
            for name, candidates in PLAN.items():
                results[model][name] = None
                for i, env in enumerate(candidates):
                    shown = " ".join("%s=%s" % kv for kv in env.items())
                    print("=== %s · %s · %s" % (model, name, shown), flush=True)
                    res, why = measure(model, env, os.path.join(LOGS, "%s-%s-%d.log" % (model, name, i)))
                    if res:
                        print("    ✓ prompt %s tok/s · gen %s tok/s · %d MiB of VRAM free" % (
                            res["prompt_tok_s"], res["gen_tok_s"], res["gpu_free"]), flush=True)
                        results[model][name] = res
                        break
                    print("    ✗ %s" % why, flush=True)
                save(results)
    except KeyboardInterrupt:
        print("\nCancelled.")
    finally:
        print("\n" + save(results))
        subprocess.run([INSTALLED_IA, "start"])


if __name__ == "__main__":
    main()
