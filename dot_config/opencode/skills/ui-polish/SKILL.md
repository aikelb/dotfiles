---
name: ui-polish
description: Diagnose, fix, and verify a focused polish pass on an existing UI. Use when an interaction jumps, flashes, pops in, feels abrupt or janky, or when asked to polish a screen, component, loading state, transition, or small interaction. Route to the relevant animation and UI craft skills for the cause, then compare the same interaction before and after.
---

# UI polish

Take one screen, component, or interaction through diagnosis, a scoped change, and verification. Follow the active repo's instructions, design system, runtime, and test conventions. If the user asks for an audit or options only, stop at findings or a comparison.

## 1. Pin down the problem

- Capture the user's wording, the affected interaction and starting state, and any relevant device, viewport, input method, network conditions, or reference. If a missing detail would change the fix, ask one focused question with concrete options.
- Read the state and rendering paths as well as the styles. Establish where the jump, wait, or visual mismatch comes from: state timing, layout, font loading, motion, rendering cost, or unclear feedback. Reproduce in a safe preview or local environment with test data where feasible.
- Record a baseline that you can compare: the action and final state, plus the relevant geometry, timing, properties, or screenshots. Write a concrete success criterion, such as “selection does not resize the row” or “a fast response goes straight to content; a slow response shows one stable loading state.”

## 2. Choose the relevant skills

Load the matching skills by exact name when available. Otherwise, when permitted, read `~/git/animations/skills/<name>/SKILL.md` and the references it calls for. Use each script's own invocation and prerequisites; prefer available project tooling and keep captures in scratch space. If the checkout, browser, or prerequisites are unavailable, use code inspection and available manual or project checks, and report the gap. These skills are selected by symptom, not run as a checklist.

| Skill | When it helps |
|---|---|
| `motion-vocabulary` | Translate subjective motion feedback (“floaty,” “abrupt,” “slow”) into a likely cause and a testable change with concrete values. |
| `motion-review` | Audit existing transitions or a motion diff. Use the static scan as a first pass and confirm its findings in code. |
| `motion-verify` | Measure actual motion, inspect frames, and compare the same actions before and after in normal and reduced-motion modes. Use the repo's browser tooling for load or state sequences the script can't reproduce. |
| `morph` | A container whose content changes (toast message → confirmation, button states, chips, cards, popovers) and pops, snaps or changes shape in one frame, or a component replaced by another element for its next state. Keep one container, animate its size, crossfade the content; covers toast enter/exit. |
| `animate` | Implement or tune motion once its purpose is clear. Use the repo's stack and tokens; adapt examples to the framework already in use. |
| `reduced-motion` | Consult whenever adding or changing movement, autoplay, or motion that communicates state. Preserve the feedback and final state when movement is reduced. |
| `motion-system` | Resolve inconsistent or missing motion conventions when the scoped fix exposes a reusable need. Reuse existing tokens first and keep broader token changes separate unless requested. |
| `motion-perf` | Diagnose device jank, dropped frames, scroll effects, or expensive rendering. Measure under comparable conditions, including CPU throttling when relevant. |
| `unslop-motion` | Simplify motion that is busy, repetitive, generic, or distracting. Consider removing motion before tuning it. |
| `motion-from-reference` | Extract timing, easing, properties, and choreography from an example the user wants to match. Distinguish measured values from estimates. |
| `motion-prototype` | Compare or tune competing motion treatments when the user wants to choose by eye or the right treatment is still unclear. |
| `form-ux` | Polish form feedback, validation, error reveals, focus, submit states, or mobile input behavior. |
| `typography` | Diagnose readability problems, font-swap flashes, or layout shifts caused by font metrics, weight changes, or wrapping. |
| `color-system` | Diagnose inconsistent state colors, weak focus or contrast, or problems specific to light or dark themes. |

If the cause is outside those skills (for example, stale async state or a layout shift from an unsized image), diagnose it with the repo's own UI and testing tools.

## 3. Make the smallest effective change

- Tie the fix to the cause. Correct the state or layout problem before adding motion. For a motion change, specify what moves, when, its from/to values, timing or spring, and reduced-motion behavior.
- Reuse existing components and tokens. Preserve semantics, focus, keyboard and touch behavior, and meaningful loading and error feedback. For transitions involving async state, cover fast and slow responses and repeated or interrupted actions where relevant.
- If there is a consequential layout or behavior decision the user hasn't made, show the smallest useful set of options and recommend one. Prototype when seeing the options in motion will materially help.
- Work directly unless delegation is requested or required by project instructions. If delegating, provide the repro, success criterion, scope, and the relevant specialist guidance the worker can use within its access.

## 4. Verify and hand off

- Run the repo's relevant checks. Repeat the baseline action under matching conditions and compare what changed. Match verification to the issue: inspect motion frames and reduced motion for a transition; compare geometry for layout shift; try fast and throttled responses for loading; exercise keyboard and focus for interactive controls.
- Prefer observable assertions (bounds, focus, resulting state) to brittle exact pixels or arbitrary sleeps. If a layout result depends on font metrics or scrollbars, verify in the relevant browser or CI environment when available.
- Summarize the cause, fix, before/after evidence, checks run, and anything that still needs a device or a human eye. Finish at the verified change and handoff; release steps are outside this skill.
