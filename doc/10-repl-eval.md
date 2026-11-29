# 10 — Evaluating in the REPL

- **Commit:** `6183526 feat(repl): evaluate input and print values`
- **Book:** §3 continuation + REPL wiring
- **Files:** `repl/repl.go`, `repl/repl_test.go`, `README.md`
- **Depends on:** commits `45dbe8e`–`644cd29`.

## Goal

Replace the AST printer with evaluation. The loop now lexes, parses, evaluates and prints one
value per line. The environment lives outside the loop, so `let` on one line is visible on the
next.

## The loop

```go
func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	env := object.NewEnvironment()

	for {
		fmt.Fprint(out, PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()
		l := lexer.New(line)
		p := parser.New(l)

		program := p.ParseProgram()
		if len(p.Errors()) != 0 {
			printParserErrors(out, p.Errors())
			continue
		}

		evaluated := evaluator.Eval(program, env)
		if evaluated != nil {
			io.WriteString(out, evaluated.Inspect())
			io.WriteString(out, "\n")
		}
	}
}
```

Three details:

- `env` is created **before** the loop. Moving it inside would make every line forget its
  bindings.
- `evaluated != nil` suppresses output for `let`, which the evaluator returns `nil` for.
- Runtime errors are `*object.Error` values, so they print through `Inspect()` as
  `ERROR: ...` and do not stop the loop.

## What each line prints

| Input | Output | Why |
|---|---|---|
| `5;` | `5` | last expression statement |
| `let x = 5;` | nothing | `let` returns `nil` |
| `x + 5;` | `10` | lookup in the shared environment |
| `5 + true;` | `ERROR: type mismatch: INTEGER + BOOLEAN` | error object |
| `let = 5;` | parser errors block | parser never reaches `Eval` |

## Tests

```go
func TestStartEvaluatesExpressions(t *testing.T) {
	in := strings.NewReader("5;\n")
	out := &bytes.Buffer{}
	Start(in, out)

	want := ">> 5\n>> "
	// ...
}
```

- `TestStartEvaluatesExpressions` — `5;` prints `5`.
- `TestStartKeepsBindingsAcrossLines` — `let x = 5;` then `x + 5;` prints `10` (and the
  `let` line prints nothing).
- `TestStartPrintsParserErrors` — malformed input shows `parser errors`.
- `TestStartPrintsRuntimeErrors` — `5 + true;` contains `ERROR: type mismatch: ...`.

The trailing `>> ` appears because the prompt is printed before `Scan()` detects EOF.

## Demo

```text
$ go run .
Hello xshubhamg, This is the Banana Programming Language!
Feel free to type in commands
>> let add = fn(x, y) { x + y; };
>> add(5, 10);
15
>> 1 + 2 * 3;
7
>> let newAdder = fn(x) { fn(y) { x + y; }; };
>> let addTwo = newAdder(2);
>> addTwo(3);
5
>> 5 + true;
ERROR: type mismatch: INTEGER + BOOLEAN
```

## Gotchas

- An empty line parses to an empty program; `Eval` returns `nil`; nothing prints.
- The REPL parses one line at a time, so multi-line `fn` bodies and `if` blocks cannot span
  lines. A brace-balancing reader is a later extension.
- Runtime errors do not terminate the session. That is useful while learning; a script mode
  would want a non-zero exit status.
- The parser is still recreated per line. Only the environment persists. If you later add
  macros or a global type checker, that split is the thing to revisit.
- `Inspect()` is the user-facing printer and differs from the AST's `String()`: `Function`
  prints `fn(x) {\n...\n}` instead of a parenthesized debug form.

## Checkpoint

1. Why is `env` created outside the loop?
2. Why does `let x = 5;` print nothing while `5;` prints `5`?
3. What has to change to support a function body typed across several lines?
