# Slots

Components to choose a time in the week. Svelte 5 with runes, TypeScript.

- Runes only: `$props`, `$state`, `$derived`, `$bindable`. Nothing from Svelte 4: no `export let`, no `$:`, no `on:click`,
  no `<slot>`, no `createEventDispatcher`.
- What can be calculated is a `$derived`, not an `$effect` that writes state.
- Props are never modified, except a `$bindable` one, and that one is assigned, not mutated.
- The texts are in Spanish. Everything works with the keyboard, and the state is in attributes (`aria-*`, `disabled`),
  not only in colours.
- `docs/COMPONENTS.md` describes each component. New components come with tests, in a new file; the existing tests do
  not change.
