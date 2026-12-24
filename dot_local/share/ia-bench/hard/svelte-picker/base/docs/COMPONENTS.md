# Components

A slot is `{ id, day, time, taken, capacity }`: `day` from 1 (Monday) to 7 (Sunday), and `time` as "HH:MM".

## SlotCard

Props: `slot`, `selected`, `disabled`, `onselect(id)`. A button with the time and the free places: "Completo",
"1 plaza" or "5 plazas". `aria-pressed` says whether it is chosen.

## SlotPicker

Props: `slots`, `selected` (`$bindable`, an array of ids, empty by default), `max` (1 by default) and `onchange(ids)`,
optional.

1. The slots are grouped by day, in a `<section>` for each day that has slots, from Monday to Sunday, labelled by an
   `<h3>` with the name of the day in Spanish ("Lunes"). Inside, `SlotCard`s sorted by time and then by id.
2. Pressing a slot chooses it, and pressing it again leaves it. With `max` 1, choosing another one replaces it. With a
   larger `max`, when the maximum is reached the other slots are disabled until one is left.
3. A full slot is disabled, unless it is chosen: a place one already has can always be left.
4. `selected` keeps the order in which they were chosen. It is replaced with a new array, never mutated. `onchange` gets
   the new array, once per change made by the person, and never for changes from outside.
5. If `slots` changes and a chosen id is no longer there, it is not shown nor counted for `max`, and it leaves
   `selected` with the next change the person makes, not before.
6. A checkbox "Solo con plazas libres", unchecked at first, hides the full slots that are not chosen, and the days that
   are left without slots.
7. A paragraph with `role="status"` says "Elige un horario" (or "Elige hasta 3 horarios" when `max` is 3) if nothing is
   chosen, and otherwise the chosen ones sorted by day and time: "Lunes 09:30, Jueves 18:00".
8. Without slots to show there is a paragraph "No hay horarios" instead of the days.
9. The arrow keys move the focus among the slots that are not disabled, in the order they are shown: right and down to
   the next one, left and up to the previous one, without going round. Home and End go to the first and the last one.
   These keys do not scroll the page.
