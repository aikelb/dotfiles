Write the file `query.ts`, in TypeScript with strict types and without dependencies. It keeps the filters of a list in
the query of the URL:

```ts
export type Filters = { q: string; tags: string[]; page: number; sort: "name" | "date"; archived: boolean };
export const DEFAULTS: Filters; // { q: "", tags: [], page: 1, sort: "name", archived: false }
export function parse(search: string): Filters;
export function format(filters: Filters, current?: string): string;
```

- `parse` accepts the query with or without `?` at the start. A value that is missing or not valid gets its default, and
  never throws. `page` is an integer from 1, written only with digits. `archived` is true only with `1`. `q` has the
  spaces around it removed.
- `tags` is repeated: `tag=a&tag=b`. They have the spaces around removed, and empty and repeated ones are left out,
  keeping the order of the first time.
- With a repeated `q`, `page`, `sort` or `archived`, the first one counts.
- `format` returns the query with `?`, or `""` if nothing is left. It leaves out what is equal to the default, and always
  uses the order `q`, `tag`, `sort`, `archived`, `page`. It normalizes the values as `parse` does.
- `current` is the query of the page now: its other parameters are kept, after the ones of the filters, in their order
  and with their repetitions; the ones of the filters are replaced.
- Nobody can change `DEFAULTS` through a result of `parse`, nor the array received by `format`.
