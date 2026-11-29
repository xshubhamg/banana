# 16 — File mode and example programs

- **Commit:** `c991d6d feat: add file mode and six example programs`
- **Book:** beyond §4.6 (INDEX definition of done)
- **Files:** `main.go`, `repl/repl.go`, `repl/repl_test.go`, `examples/`
- **Depends on:** chapters 1–4.

## Goal

The INDEX definition of done asks for runnable examples. The REPL parses one line at a time,
so a multi-line function cannot be entered interactively: every `fn` body would have to fit
on one line. File mode reads the whole file and evaluates it as a single program.

## Dispatch in `main`

```go
func main() {
	if len(os.Args) > 1 {
		repl.RunFile(os.Args[1], os.Stdout)
		return
	}

	// greeting + repl.Start(...)
}
```

No subcommand parser: one optional path is enough for the book project. A real CLI would add
flags later.

## `RunFile`

```go
func RunFile(path string, out io.Writer) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(out, "could not read %s: %s\n", path, err)
		return
	}

	l := lexer.New(string(data))
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		printParserErrors(out, p.Errors())
		return
	}

	env := object.NewEnvironment()
	evaluated := evaluator.Eval(program, env)
	if evaluated != nil && evaluated.Type() != object.NULL_OBJ {
		io.WriteString(out, evaluated.Inspect())
		io.WriteString(out, "\n")
	}
}
```

Differences from the REPL loop:

- reads the file once, so functions and blocks can span lines;
- shares one environment for the whole file;
- suppresses a final `null`, so a script ending in `puts(...)` does not print an extra line;
- reports file read errors and parser errors to the same writer.

## Test

```go
func TestRunFileEvaluatesWholeProgram(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program.banana")
	code := "let add = fn(x, y) {\n  x + y;\n};\nadd(2, 3);\n"

	os.WriteFile(path, []byte(code), 0o644)

	out := &bytes.Buffer{}
	RunFile(path, out)

	if out.String() != "5\n" {
		t.Errorf("wrong output. got=%q", out.String())
	}
}
```

The embedded newlines are the point: this would fail through the line-based REPL.

## Examples

`examples/` holds six programs, each runnable with `go run . examples/<name>.banana`:

| File | Demonstrates |
|---|---|
| `fib.banana` | recursion, `if` as an expression |
| `factorial.banana` | recursion, implicit return |
| `map-filter.banana` | higher-order functions, arrays, `first`/`rest`/`push`/`len` |
| `closures.banana` | functions returning functions, captured environments |
| `hash-lookup.banana` | hash literals, string keys, nested index expressions |
| `strings.banana` | concatenation, `len`, recursion on strings |

`map-filter.banana` is the proof that the pieces compose: `map` and `filter` are written in
Monkey using only `len`, `first`, `rest` and `push`.

## Gotchas

- The REPL still reads one line per program. File mode is not multi-line continuation; it is
  a different entry point.
- There are no comments in the language. `//` is two division tokens, so a commented file
  fails to parse.
- `puts` prints each argument on a separate line. Multi-argument examples therefore produce
  several lines, not one formatted line.
- File mode prints the final value only if it is non-null. This is a deliberate difference
  from the REPL; document it if the language grows a `--quiet` flag.
- The environment is per-invocation. There is no module system or persistent session.

## Checkpoint

1. Why can a multi-line function run from a file but not from the REPL?
2. Why does `RunFile` suppress a final `null`?
3. What would it take to support comments without changing the parser?
