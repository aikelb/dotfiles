<!-- Chooses one or several slots of the week. See docs/COMPONENTS.md. -->
<script lang="ts">
  import SlotCard from "./SlotCard.svelte";
  import { DAYS, free, type Slot } from "./slots.ts";

  type Props = { slots: Slot[]; selected?: string[]; max?: number; onchange?: (ids: string[]) => void };

  let { slots, selected = $bindable([]), max = 1, onchange }: Props = $props();

  const uid = $props.id();
  let onlyFree = $state(false);
  let root: HTMLElement;

  const sorted = $derived(slots.toSorted((a, b) => a.day - b.day || a.time.localeCompare(b.time) || (a.id < b.id ? -1 : 1)));
  const present = $derived(selected.filter((id) => slots.some((slot) => slot.id === id)));
  const chosen = $derived(sorted.filter((slot) => present.includes(slot.id)));
  const shown = $derived(onlyFree ? sorted.filter((slot) => free(slot) > 0 || present.includes(slot.id)) : sorted);
  const days = $derived(
    DAYS.map((name, i) => ({ name, slots: shown.filter((slot) => slot.day === i + 1) })).filter((day) => day.slots.length > 0),
  );
  const status = $derived(
    chosen.length > 0
      ? chosen.map((slot) => `${DAYS[slot.day - 1]} ${slot.time}`).join(", ")
      : max > 1 ? `Elige hasta ${max} horarios` : "Elige un horario",
  );

  function isDisabled(slot: Slot) {
    if (present.includes(slot.id)) return false;
    return free(slot) === 0 || (max > 1 && present.length >= max);
  }

  function toggle(id: string) {
    if (present.includes(id)) selected = present.filter((other) => other !== id);
    else selected = max > 1 ? [...present, id] : [id];
    onchange?.(selected);
  }

  function move(event: KeyboardEvent) {
    const buttons = [...root.querySelectorAll<HTMLButtonElement>("button[data-slot]:not(:disabled)")];
    const current = buttons.findIndex((button) => button === event.target);
    if (current < 0) return;
    const last = buttons.length - 1;
    const targets: Record<string, number> = {
      ArrowRight: Math.min(current + 1, last), ArrowDown: Math.min(current + 1, last),
      ArrowLeft: Math.max(current - 1, 0), ArrowUp: Math.max(current - 1, 0), Home: 0, End: last,
    };
    const target = targets[event.key];
    if (target === undefined) return;
    event.preventDefault();
    buttons[target]?.focus();
  }
</script>

<div bind:this={root} role="group" aria-label="Horarios" onkeydown={move}>
  <label><input type="checkbox" bind:checked={onlyFree} /> Solo con plazas libres</label>
  <p role="status">{status}</p>
  {#each days as day (day.name)}
    <section aria-labelledby="{uid}-{day.name}">
      <h3 id="{uid}-{day.name}">{day.name}</h3>
      {#each day.slots as slot (slot.id)}
        <SlotCard {slot} selected={present.includes(slot.id)} disabled={isDisabled(slot)} onselect={toggle} />
      {/each}
    </section>
  {:else}
    <p>No hay horarios</p>
  {/each}
</div>
