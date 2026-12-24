import { afterEach, expect, test } from "bun:test";
import { flushSync, mount, unmount } from "svelte";

import SlotCard from "../src/SlotCard.svelte";

let component: ReturnType<typeof mount> | undefined;
afterEach(async () => {
  if (component) await unmount(component);
  document.body.innerHTML = "";
});

test("a card says the free places and tells when it is pressed", () => {
  const pressed: string[] = [];
  const slot = { id: "a", day: 1, time: "09:30", taken: 3, capacity: 4 };
  component = mount(SlotCard, { target: document.body, props: { slot, onselect: (id: string) => pressed.push(id) } });
  const button = document.querySelector("button")!;
  expect(button.textContent?.replace(/\s+/g, " ").trim()).toBe("09:30 1 plaza");
  button.click();
  flushSync();
  expect(pressed).toEqual(["a"]);
});
