# 15 — `puts` and the finished interpreter

- **Commit:** `c7c90fc feat(evaluator): add puts builtin and finish chapter 4`
- **Book:** §4.6 (pp. 198–199)
- **Files:** `evaluator/builtins.go`, `README.md`
- **Depends on:** commit `9ee16c2`.

## Goal

The last missing capability is output. Everything else can compute, but nothing can talk to
the outside world. `puts` prints each argument on its own line and returns `null`.

## Implementation

```go
"puts": &object.Builtin{
	Fn: func(args ...object.Object) object.Object {
		for _, arg := range args {
			fmt.Println(arg.Inspect())
		}

		return NULL
	},
},
```

There is no arity check: `puts` is variadic and accepts zero or more arguments. It relies on
`Inspect()`, which every `Object` implements, so it can print integers, strings, arrays,
hashes, functions and errors without a type switch.

## Why it returns `NULL`

Printing is a side effect, not a value. Returning `NULL` means:

- `let x = puts("hi");` binds `null` to `x`;
- using `puts(...)` as an operand falls through to normal null behavior instead of inventing
  a fake value;
- the REPL prints `null` after the output, which is the book's expected behavior.

## Session

```text
>> puts("Hello!")
Hello!
null
>> puts(1234)
1234
null
>> puts("hello", "world", "how", "are", "you")
hello
world
how
are
you
null
```

The `null` lines come from the REPL printing the evaluated result. In file mode (note 16) the
final `null` is suppressed.

## Tests

The book has no automated test for `puts` because it writes to the process stdout, not to an
injected writer. The evaluator tests cover the builtin table, arity checks and error messages
for the other builtins; `puts` is verified manually and by the example programs.

If you want a test later, swap `os.Stdout` for a pipe or route builtins through an injected
writer — a small refactor that also makes builtin output testable.

## What the interpreter now supports

- values: integers, booleans, strings, null, arrays, hashes, functions, builtins, errors;
- expressions: prefix/infix operators, calls, indexing, hash literals, `if`/`else`,
  function literals;
- statements: `let`, `return`, expression statements;
- semantics: lexical scope, closures, error propagation, immutable arrays, hashable keys.

That is the complete Monkey language from the book. Remaining ideas are extensions:
assignment/mutation, comments, string escapes, `while`/loops, modules, a bytecode compiler.

## Gotchas

- `puts` writes to the real process stdout with `fmt.Println`, not to the REPL's `out`
  writer. Captured REPL tests cannot see its output.
- Array/hash `Inspect()` output is debug-oriented: strings inside collections print without
  quotes.
- Functions print with braces and a newline:

  ```text
  >> puts(fn(x) { x * x })
  fn(x) {
  (x * x)
  }
  null
  ```

## Checkpoint

1. Why does `puts` return `NULL` instead of the last printed value?
2. Why is there no arity check in `puts` while `len` has one?
3. What is the difference between `Inspect()` and the AST's `String()` here?
