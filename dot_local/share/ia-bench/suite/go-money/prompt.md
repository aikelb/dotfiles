Write the file `money.go` of a Go package called `money`:

```go
// ParseEUR reads an amount written the Spanish way and returns the cents.
func ParseEUR(s string) (int64, error)
```

- The decimal separator is the comma, and thousands can be separated with dots: `1.234,56`, `1234,56` and `12` are valid.
- If there are dots, they separate groups of exactly three digits, and the first group has from one to three:
  `1.23`, `1234.567` and `.500` are errors. There are no dots after the comma.
- After the comma there are one or two digits: `3,5` is 350 cents. `3,` and `,50` are errors.
- There can be a minus sign at the start, right before the first digit, and a euro sign at the end, with or without
  spaces before it (also U+00A0 and U+202F). Spaces around everything are ignored. Nothing else is valid.
- An amount that does not fit in an int64 of cents is an error. `-0,00` is 0.
