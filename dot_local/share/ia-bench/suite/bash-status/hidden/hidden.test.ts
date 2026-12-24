import { afterEach, beforeEach, expect, test } from "bun:test";
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const script = resolve("status.sh");
let home: string;
// The fake curl gets what to do from the url: http://CODE/SECONDS. It writes down when it starts and ends.
const CURL = `#!/bin/bash
printf '%s\\n' "$*" >> "$HOME/calls"
url="\${!#}"; rest="\${url#http://}"; code="\${rest%%/*}"
echo + >> "$HOME/steps"
[[ $rest == */* ]] && sleep "\${rest#*/}"
echo - >> "$HOME/steps"
echo "noise" >&2
if [[ $code == down ]]; then printf 000; exit 7; fi
if [[ $code == cut ]]; then printf 200; exit 18; fi
printf '%s' "$code"
`;
beforeEach(() => {
  home = mkdtempSync(join(tmpdir(), "status-"));
  mkdirSync(join(home, "bin"));
  mkdirSync(join(home, "tmp"));
  writeFileSync(join(home, "bin/curl"), CURL);
  chmodSync(join(home, "bin/curl"), 0o755);
});
afterEach(() => rmSync(home, { recursive: true, force: true }));
function status(list: string, ...args: string[]) {
  const env = { ...process.env, HOME: home, TMPDIR: join(home, "tmp"), PATH: `${join(home, "bin")}:${process.env.PATH}` };
  const { stdout, stderr, exitCode } = Bun.spawnSync(["bash", script, ...args], { env, stdin: Buffer.from(list), timeout: 10_000 });
  return { out: stdout.toString(), err: stderr.toString(), code: exitCode };
}
const lines = (file: string) => (existsSync(join(home, file)) ? readFileSync(join(home, file), "utf8").trim().split("\n") : []);

test("all fine", () => {
  expect(status("web http://200\napi\thttp://200  200")).toEqual({ out: "ok web 200\nok api 200\n", err: "", code: 0 });
  const call = "-sS -o /dev/null -w %{http_code} --max-time 5 http://200";
  expect(lines("calls")).toEqual([call, call]);
});
test("codes", () => {
  const list = "a http://204 2xx\nb http://301 2xx,301\nc http://404\nd http://302 30x,2xx\ne http://500 2xx,301\nf http://200 xxx\n";
  expect(status(list)).toMatchObject({ out: "ok a 204\nok b 301\nFAIL c 404\nok d 302\nFAIL e 500\nok f 200\n", code: 1 });
});
test("curl fails", () => {
  expect(status("a http://down\nb http://cut\nc http://down 000,xxx\nd http://200\n")).toEqual({ out: "FAIL a error\nFAIL b error\nFAIL c error\nok d 200\n", err: "", code: 1 });
});
test("keeps the order, and works at once", () => {
  const started = Date.now();
  expect(status("a http://200/0.8\nb http://200/0.4\nc http://200/0.1\nd http://200/0.6\n").out).toBe("ok a 200\nok b 200\nok c 200\nok d 200\n");
  expect(Date.now() - started).toBeLessThan(1700);
});
test("no more than the limit", () => {
  const list = Array.from({ length: 7 }, (_, i) => `p${i} http://200/0.2`).join("\n");
  expect(status(list, "-j", "2", "-t", "9").code).toBe(0);
  let now = 0;
  const most = Math.max(...lines("steps").map((step) => (now += step === "+" ? 1 : -1)));
  expect(most).toBe(2);
  expect(lines("calls")[0]).toContain("--max-time 9");
});
test("comments and empty lines", () => {
  expect(status("# web http://1\n\n   # x\n \t \n  web   http://200  \n").out).toBe("ok web 200\n");
  expect(status("")).toEqual({ out: "", err: "", code: 0 });
});
test("odd names", () => {
  expect(status("* http://200\n$HOME http://200\na\\b http://200\n-n http://200\n").out).toBe("ok * 200\nok $HOME 200\nok a\\b 200\nok -n 200\n");
});
test("wrong input is found before asking", () => {
  for (const list of ["ok http://200\nweb\n", "web http://200 200 x\n", "web http://200 20\n", "web http://200 2xx,\n", "web http://200 abc\n"]) {
    const { code, err, out } = status(list);
    expect([list, code, err !== "", out]).toEqual([list, 2, true, ""]);
  }
  for (const args of [["-j", "0"], ["-t", "x"], ["-z"], ["-t"], ["-j", "2.5"]]) expect([args, status("web http://200", ...args).code]).toEqual([args, 2]);
  expect(lines("calls")).toEqual([]);
});
test("leaves nothing behind", () => {
  expect(status("a http://200\nb http://down\n").code).toBe(1);
  expect(readdirSync(join(home, "tmp"))).toEqual([]);
});
