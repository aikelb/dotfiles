import { afterEach, beforeEach, expect, test } from "bun:test";
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

let home: string;
const script = resolve("scripts/deploy.sh");
const path = (...parts: string[]) => join(home, ...parts);
const read = (...parts: string[]) => readFileSync(path(...parts), "utf8");
const envFile = (name: string) => read("services", name, ".env");

/** A fake that writes down how it is called, and then runs the rest. */
function fake(name: string, body = "") {
  writeFileSync(path("bin", name), `#!/bin/bash\nprintf '%s\\n' "${name} $*" >> "$HOME/calls"\n${body}\n`);
  chmodSync(path("bin", name), 0o755);
}

function service(name: string, env: string, health?: string) {
  mkdirSync(path("services", name), { recursive: true });
  writeFileSync(path("services", name, "compose.yml"), "services: {}\n");
  writeFileSync(path("services", name, ".env"), env);
  if (health) writeFileSync(path("services", name, "health"), health);
}

beforeEach(() => {
  home = mkdtempSync(join(tmpdir(), "my deploy-"));
  mkdirSync(path("bin"));
  for (const name of ["docker", "curl", "sleep"]) fake(name);
  service("web", "# TAG=0.9\nTAG=1.0\nMY_TAG=x\nURL=a&b/c\\d\n\nNAME='my web'\n", "http://localhost/up?a=1&b=2");
  service("api", "PORT=1\nTAG=2.0\n");
});
afterEach(() => rmSync(home, { recursive: true, force: true }));

const environment = () => ({ PATH: `${path("bin")}:${process.env.PATH}`, HOME: home, ROOT: home, STATE: path("the state") });
function deploy(...args: string[]) {
  const { stdout, stderr, exitCode } = Bun.spawnSync(["bash", script, ...args], { env: environment(), timeout: 10_000 });
  return { out: stdout.toString(), err: stderr.toString(), code: exitCode };
}
/** The calls to the fakes, without the path of the compose file. */
const calls = () => (existsSync(path("calls")) ? read("calls").trim().split("\n") : [])
  .map((line) => line.replace(`-f ${home}/services/`, "").replace("/compose.yml", ""));
const history = () => read("the state/history.tsv").trim().split("\n").map((line) => line.split("\t"));
const untouched = () => expect([calls(), existsSync(path("the state")), envFile("api")]).toEqual([[], false, "PORT=1\nTAG=2.0\n"]);

test("changes only the tag, with paths that have spaces", () => {
  chmodSync(path("services/web/.env"), 0o600);
  const { out, code } = deploy("web=1.1", "api=2.1_b");
  expect([code, out]).toEqual([0, "web: 1.0 -> 1.1\napi: 2.0 -> 2.1_b\n"]);
  expect(envFile("web")).toBe("# TAG=0.9\nTAG=1.1\nMY_TAG=x\nURL=a&b/c\\d\n\nNAME='my web'\n");
  expect(statSync(path("services/web/.env")).mode & 0o777).toBe(0o600);
  expect(calls()).toEqual([
    "docker compose web config -q", "docker compose web pull -q", "docker compose web up -d",
    "curl -fsS --max-time 3 http://localhost/up?a=1&b=2",
    "docker compose api config -q", "docker compose api pull -q", "docker compose api up -d",
  ]);
});

test("strange .env files", () => {
  service("none", "PORT=1");
  service("quoted", 'TAG=1\nTAG="1.5"');
  service("empty", "");
  expect(deploy("none=3", "quoted=2", "empty=4").out).toBe("none: none -> 3\nquoted: 1.5 -> 2\nempty: none -> 4\n");
  expect(envFile("none").trimEnd()).toBe("PORT=1\nTAG=3");
  expect(envFile("quoted").trimEnd()).toBe("TAG=1\nTAG=2");
  expect(envFile("empty").trimEnd()).toBe("TAG=4");
  service("quoted", "TAG='7'\n");
  expect(deploy("quoted=7").out).toBe("quoted: already at 7\n");
});

test("checks everything before touching anything", () => {
  mkdirSync(path("services/half"));
  writeFileSync(path("services/half/.env"), "TAG=1\n");
  const wrong = [[], ["api"], ["api="], ["api=3", "nope=1"], ["api=3", "half=2"], ["api=3", "../api=1"], ["api=3", "api=4"], ["api=a b"],
    ["api=-x"], ["api=a/b"], ["api=" + "x".repeat(129)], ["--keep", "0", "api=3"], ["--keep", "x", "api=3"], ["--force", "api=3"], ["--keep"]];
  for (const args of wrong) {
    const { code, err, out } = deploy(...args);
    expect([args, code, err !== "", out]).toEqual([args, 2, true, ""]);
  }
  untouched();
});

test("already at the version", () => {
  const { code, out } = deploy("web=1.0", "api=2.1");
  expect([code, out]).toEqual([0, "web: already at 1.0\napi: 2.0 -> 2.1\n"]);
  expect(calls()).toHaveLength(3);
  expect(readdirSync(path("the state/backups"))).toEqual(["api"]);
});

test("dry run", () => {
  expect(deploy("--dry-run", "api=2.1", "web=1.0")).toMatchObject({ code: 0, out: "api: 2.0 -> 2.1\nweb: already at 1.0\n" });
  untouched();
  expect(deploy("--dry-run", "nope=1").code).toBe(2);
});

test("keeps the last copies", () => {
  const before: string[] = [];
  for (const tag of ["a", "b", "c", "d"]) {
    before.push(envFile("api"));
    expect(deploy("--keep", "3", `api=${tag}`).code).toBe(0);
  }
  const names = readdirSync(path("the state/backups/api")).sort();
  expect(names.map((name) => read("the state/backups/api", name))).toEqual(before.slice(1));
});

test("history", () => {
  deploy("api=2.1");
  fake("docker", '[[ $* == *pull* ]] && exit 1; true');
  deploy("api=2.2");
  const lines = history();
  for (const [time] of lines) expect(time).toMatch(/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/);
  expect(lines.map((line) => line.slice(1))).toEqual([["api", "2.0", "2.1", "ok"], ["api", "2.1", "2.2", "failed"]]);
});

test("a failed pull restores the file and stops", () => {
  const original = envFile("web");
  fake("docker", 'echo noise; [[ $* == *pull* ]] && exit 1; true');
  const { code, out, err } = deploy("web=1.1", "api=2.1");
  expect([code, out]).toEqual([1, ""]);
  expect(err).toContain("web: rolled back to 1.0\n");
  expect(envFile("web")).toBe(original);
  expect(calls()).toEqual(["docker compose web config -q", "docker compose web pull -q"]);
});

test("without health it goes back to the old version", () => {
  // Writes down the tag with which each `up` runs
  fake("docker", `[[ $* == *up* ]] && grep '^TAG=' "${path("services/web/.env")}" >> "$HOME/ups"; true`);
  fake("curl", "exit 22");
  const { code, err } = deploy("web=1.1");
  expect(code).toBe(1);
  expect(err).toContain("web: rolled back to 1.0\n");
  expect(read("ups")).toBe("TAG=1.1\nTAG=1.0\n");
  const attempts = calls().filter((call) => /^(curl|sleep)/.test(call)).map((call) => call.split(" ")[0]);
  expect(attempts.join(" ")).toBe("curl sleep curl sleep curl sleep curl sleep curl");
});

test("a slow start is not a failure, and a failed rollback is told", () => {
  fake("curl", '[[ $(grep -c ^curl "$HOME/calls") -ge 3 ]]');
  expect(deploy("web=1.1")).toMatchObject({ code: 0, out: "web: 1.0 -> 1.1\n" });
  expect(calls().filter((call) => call === "sleep 2")).toHaveLength(2);
  fake("docker", '[[ $* == *up* ]] && exit 1; true');
  const { code, err } = deploy("api=9");
  expect(code).toBe(1);
  expect(err).toContain("api: could not roll back\n");
  expect(envFile("api")).toBe("PORT=1\nTAG=2.0\n");
});

async function until(ready: () => boolean) {
  for (let i = 0; i < 200 && !ready(); i++) await Bun.sleep(25);
  expect(ready()).toBe(true);
}

test("only one at a time, and a killed one does not block", async () => {
  fake("docker", 'if [[ $* == *pull* && ! -e "$HOME/go" ]]; then touch "$HOME/inside"; exec /bin/sleep 3; fi');
  const first = Bun.spawn(["bash", script, "api=2.1"], { env: environment(), stdout: "ignore", stderr: "ignore" });
  await until(() => existsSync(path("inside")));
  const started = Date.now();
  expect(deploy("web=1.1").code).toBe(75);
  expect(Date.now() - started).toBeLessThan(2000);
  first.kill("SIGKILL");
  await first.exited;
  writeFileSync(path("go"), "");
  await Bun.sleep(3200); // the fake may still have the lock
  expect(deploy("web=1.1").code).toBe(0);
}, 20_000);

test("a signal in the middle rolls back", async () => {
  fake("docker", 'if [[ $* == *up* && ! -e "$HOME/inside" ]]; then touch "$HOME/inside"; /bin/sleep 1; fi');
  const running = Bun.spawn(["bash", script, "api=2.1"], { env: environment(), stdout: "ignore", stderr: "pipe" });
  await until(() => existsSync(path("inside")));
  running.kill("SIGTERM");
  expect(await running.exited).toBe(143);
  expect(await new Response(running.stderr).text()).toContain("api: rolled back to 2.0\n");
  expect(envFile("api")).toBe("PORT=1\nTAG=2.0\n");
  expect(calls().filter((call) => call.endsWith("up -d"))).toHaveLength(2);
}, 20_000);
