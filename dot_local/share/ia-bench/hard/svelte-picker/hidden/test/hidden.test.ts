import { afterEach, expect, test } from "bun:test";
import { readdirSync, readFileSync } from "node:fs";
import { flushSync, mount, unmount } from "svelte";

import type { Slot } from "../src/slots.ts";

const slot = (id: string, day: number, time: string, taken = 0, capacity = 5): Slot => ({ id, day, time, taken, capacity });
const week = () => [slot("thu", 4, "18:00"), slot("mon2", 1, "18:00"), slot("mon1", 1, "09:30"), slot("full", 1, "12:00", 5), slot("sun", 7, "10:00", 5)];

type Host = { get(): string[]; set(ids: string[]): void; setSlots(slots: Slot[]): void };
let host: (Host & Record<string, unknown>) | undefined;
let changes: string[][] = [];

async function open(props: Record<string, unknown> = {}) {
  const { default: Component } = await import("./Host.svelte");
  changes = [];
  host = mount(Component, { target: document.body, props: { slots: week(), onchange: (ids: string[]) => changes.push(ids), ...props } }) as never;
  flushSync();
  return host!;
}

afterEach(async () => {
  if (host) await unmount(host);
  host = undefined;
  document.body.innerHTML = "";
});

const all = (selector: string) => [...document.querySelectorAll<HTMLElement>(selector)];
const text = (element: Element | null) => element?.textContent?.replace(/\s+/g, " ").trim();
const button = (id: string) => document.querySelector<HTMLButtonElement>(`button[data-slot="${id}"]`)!;
const press = (id: string) => { button(id).click(); flushSync(); };
const shown = () => all("button[data-slot]").map((b) => b.dataset.slot);
const disabled = () => all("button[data-slot]").filter((b) => (b as HTMLButtonElement).disabled).map((b) => b.dataset.slot);
const pressed = () => all('button[data-slot][aria-pressed="true"]').map((b) => b.dataset.slot);
const status = () => text(document.querySelector('[role="status"]'));

test("groups by day and sorts", async () => {
  await open();
  expect(all("section h3").map(text)).toEqual(["Lunes", "Jueves", "Domingo"]);
  expect(shown()).toEqual(["mon1", "full", "mon2", "thu", "sun"]);
  expect(all("section")[0]?.querySelectorAll("button[data-slot]")).toHaveLength(3);
  for (const section of all("section")) {
    const label = section.getAttribute("aria-labelledby");
    expect(label && document.getElementById(label)?.tagName).toBe("H3");
  }
});

test("chooses one, replaces it and leaves it", async () => {
  const picker = await open();
  expect(status()).toBe("Elige un horario");
  expect(disabled()).toEqual(["full", "sun"]);
  press("mon1");
  expect([picker.get(), pressed(), status()]).toEqual([["mon1"], ["mon1"], "Lunes 09:30"]);
  press("thu");
  expect([picker.get(), pressed(), status()]).toEqual([["thu"], ["thu"], "Jueves 18:00"]);
  press("thu");
  expect([picker.get(), pressed(), status()]).toEqual([[], [], "Elige un horario"]);
  expect(changes).toEqual([["mon1"], ["thu"], []]);
});

test("chooses several up to the maximum", async () => {
  const picker = await open({ max: 2 });
  expect(status()).toBe("Elige hasta 2 horarios");
  press("thu");
  press("mon1");
  expect([picker.get(), status()]).toEqual([["thu", "mon1"], "Lunes 09:30, Jueves 18:00"]);
  expect(disabled()).toEqual(["full", "mon2", "sun"]);
  press("thu");
  expect([picker.get(), disabled()]).toEqual([["mon1"], ["full", "sun"]]);
});

test("a full slot that is chosen can be left", async () => {
  const picker = await open({ selected: ["full"] });
  expect([pressed(), disabled(), status()]).toEqual([["full"], ["sun"], "Lunes 12:00"]);
  press("full");
  expect([picker.get(), disabled()]).toEqual([[], ["full", "sun"]]);
});

test("never mutates, and changes from outside do not call onchange", async () => {
  const mine = Object.freeze(["mon1"]) as string[];
  const slots = Object.freeze(week()) as Slot[];
  const picker = await open({ selected: mine, slots, max: 3 });
  press("thu");
  expect(mine).toEqual(["mon1"]);
  expect(picker.get()).toEqual(["mon1", "thu"]);
  picker.set(["mon2"]);
  flushSync();
  expect([pressed(), status(), changes.length]).toEqual([["mon2"], "Lunes 18:00", 1]);
});

test("chosen slots that disappear", async () => {
  const picker = await open({ max: 2 });
  press("mon1");
  press("thu");
  picker.setSlots(week().filter(({ id }) => id !== "mon1"));
  flushSync();
  expect([picker.get(), changes.length, status(), disabled()]).toEqual([["mon1", "thu"], 2, "Jueves 18:00", ["full", "sun"]]);
  press("mon2");
  expect([picker.get(), changes.at(-1)]).toEqual([["thu", "mon2"], ["thu", "mon2"]]);
});

test("hides the full ones", async () => {
  await open({ selected: ["full"], max: 2 });
  const box = document.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
  expect(text(box.closest("label"))).toBe("Solo con plazas libres");
  expect(box.checked).toBe(false);
  box.click();
  flushSync();
  expect([shown(), all("section h3").map(text)]).toEqual([["mon1", "full", "mon2", "thu"], ["Lunes", "Jueves"]]);
  press("full");
  expect(shown()).toEqual(["mon1", "mon2", "thu"]);
});

test("without slots", async () => {
  const picker = await open({ slots: [] });
  expect(all("p").map(text)).toContain("No hay horarios");
  expect(all("section")).toHaveLength(0);
  picker.setSlots(week());
  flushSync();
  expect(all("p").map(text)).not.toContain("No hay horarios");
  expect(shown()).toHaveLength(5);
});

test("the keyboard moves the focus", async () => {
  await open();
  const key = (name: string) => {
    const event = new KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true });
    document.activeElement!.dispatchEvent(event as never);
    flushSync();
    return [(document.activeElement as HTMLElement).dataset.slot, event.defaultPrevented];
  };
  button("mon1").focus();
  expect(key("ArrowRight")).toEqual(["mon2", true]);
  expect(key("ArrowDown")).toEqual(["thu", true]);
  expect(key("ArrowDown")).toEqual(["thu", true]);
  expect(key("Home")).toEqual(["mon1", true]);
  expect(key("ArrowUp")).toEqual(["mon1", true]);
  expect(key("End")).toEqual(["thu", true]);
  expect(key("ArrowLeft")).toEqual(["mon2", true]);
  expect(key("a")).toEqual(["mon2", false]);
});

test("two pickers in the same page do not share ids", async () => {
  await open();
  const { default: Component } = await import("./Host.svelte");
  const other = mount(Component, { target: document.body, props: { slots: week() } });
  flushSync();
  const ids = all("[id]").map((element) => element.id);
  expect(ids.length).toBeGreaterThan(0);
  expect(new Set(ids).size).toBe(ids.length);
  await unmount(other);
});

test("only runes", async () => {
  await import("../src/SlotPicker.svelte");
  for (const name of readdirSync("src")) {
    const source = readFileSync(`src/${name}`, "utf8");
    for (const old of [/export let /, /^\s*\$:/m, /\son:\w+/, /<slot[\s/>]/, /createEventDispatcher/]) expect(source).not.toMatch(old);
  }
  const source = readFileSync("src/SlotPicker.svelte", "utf8");
  expect(source).toContain("$props()");
  expect(source).toContain("SlotCard");
});
