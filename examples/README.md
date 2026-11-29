# Examples

Run any file from the repo root:

```sh
go run . examples/fib.banana
go run . examples/factorial.banana
go run . examples/map-filter.banana
go run . examples/closures.banana
go run . examples/hash-lookup.banana
go run . examples/strings.banana
```

Each program prints its results with `puts`. File mode evaluates the whole file as one
program, so functions can span lines (the interactive REPL still reads one line at a time).

| File | Demonstrates |
|---|---|
| `fib.banana` | recursion, `if` as an expression |
| `factorial.banana` | recursion, implicit return |
| `map-filter.banana` | higher-order functions, arrays, `first`/`rest`/`push`/`len` |
| `closures.banana` | functions returning functions, captured environments |
| `hash-lookup.banana` | hash literals, string keys, index expressions |
| `strings.banana` | concatenation, `len`, recursion on strings |
