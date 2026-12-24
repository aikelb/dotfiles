<script lang="ts">
  import SlotPicker from "../src/SlotPicker.svelte";

  let { slots: first, selected: chosen = [], ...rest } = $props();
  let slots = $state.raw(first);
  let selected = $state.raw(chosen);

  export const get = () => selected;
  export const set = (value) => (selected = value);
  export const setSlots = (value) => (slots = value);
</script>

<SlotPicker {slots} bind:selected {...rest} />
