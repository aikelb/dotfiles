Write the file `cache.ts`, in TypeScript with strict types and without dependencies:

```ts
export type Options = { ttl: number; max: number; now?: () => number };
export type Cached<R> = { (key: string): Promise<R>; clear(key?: string): void; readonly size: number };
export function cached<R>(load: (key: string) => Promise<R>, options: Options): Cached<R>;
```

- A value is valid for `ttl` milliseconds from the moment its load ends: when exactly `ttl` have passed it is not valid.
  `now` is `Date.now` by default.
- Calls with the same key while it loads share a single load.
- An error is not kept: everybody who was waiting receives it, and the next call loads again. If `load` throws instead of
  returning a promise, the call returns a rejected promise.
- At most `max` values are kept: when one is added over the limit, the one used longest ago leaves (being loaded or
  returned is being used). Loads in progress are not counted.
- `clear(key)` forgets a key and `clear()` everything. A load that was in progress then still gives its result to those
  who were waiting, but it is not kept, and the next call starts a new one.
- `size` is the number of values kept that are still valid.
