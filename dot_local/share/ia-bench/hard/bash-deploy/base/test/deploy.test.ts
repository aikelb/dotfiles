import { expect, test } from "bun:test";
import { chmodSync, cpSync, mkdtempSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

test("changes the tag and starts the service", () => {
  const home = mkdtempSync(join(tmpdir(), "deploy-"));
  cpSync("services", join(home, "services"), { recursive: true });
  mkdirSync(join(home, "bin"));
  for (const name of ["docker", "curl", "sleep"]) {
    writeFileSync(join(home, "bin", name), `#!/bin/sh\necho "${name} $*" >> "${home}/calls"\n`);
    chmodSync(join(home, "bin", name), 0o755);
  }
  const env = { ...process.env, ROOT: home, STATE: join(home, "state"), PATH: `${join(home, "bin")}:${process.env.PATH}` };
  const { stdout, exitCode } = Bun.spawnSync(["bash", resolve("scripts/deploy.sh"), "web=1.1"], { env });
  expect([exitCode, stdout.toString()]).toEqual([0, "web: 1.0 -> 1.1\n"]);
  expect(readFileSync(join(home, "services/web/.env"), "utf8")).toBe("TAG=1.1\nPORT=8080\n");
  expect(readFileSync(join(home, "calls"), "utf8")).toContain(`docker compose -f ${home}/services/web/compose.yml up -d\n`);
});
