<!-- A slot that can be chosen. See docs/COMPONENTS.md. -->
<script lang="ts">
  import { free, type Slot } from "./slots.ts";

  type Props = { slot: Slot; selected?: boolean; disabled?: boolean; onselect: (id: string) => void };

  let { slot, selected = false, disabled = false, onselect }: Props = $props();

  const places = $derived(free(slot));
  const text = $derived(places === 0 ? "Completo" : places === 1 ? "1 plaza" : `${places} plazas`);
</script>

<button type="button" data-slot={slot.id} aria-pressed={selected} {disabled} onclick={() => onselect(slot.id)}>
  <strong>{slot.time}</strong>
  <span>{text}</span>
</button>
