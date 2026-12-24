// Compiles the components and gives the tests a DOM.
import { plugin } from "bun";
import { Window } from "happy-dom";
import { compile, compileModule } from "svelte/compiler";

plugin({
  name: "svelte",
  setup(build) {
    const strip = (code: string) => new Bun.Transpiler({ loader: "ts" }).transformSync(code);
    build.onLoad({ filter: /\.svelte$/ }, async ({ path }) => {
      const { js } = compile(await Bun.file(path).text(), { filename: path, generate: "client", runes: true, dev: true });
      return { contents: js.code, loader: "ts" };
    });
    build.onLoad({ filter: /\.svelte\.ts$/ }, async ({ path }) => {
      const { js } = compileModule(strip(await Bun.file(path).text()), { filename: path, generate: "client", dev: true });
      return { contents: js.code, loader: "js" };
    });
  },
});

const window = new Window({ url: "http://localhost" });
for (const key of Object.getOwnPropertyNames(window)) {
  if (!(key in globalThis)) Object.defineProperty(globalThis, key, { value: Reflect.get(window, key), configurable: true, writable: true });
}
Object.assign(globalThis, { window, document: window.document, Event: window.Event, KeyboardEvent: window.KeyboardEvent });
