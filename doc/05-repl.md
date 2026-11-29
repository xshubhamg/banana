# 05 — Wiring the parser into the REPL

- **Commit:** `35d5ccb feat(repl): parse input and print the ast`
- **Book:** §2.9 (pp. 100–102)
- **Files:** `repl/repl.go`, `repl/repl_test.go`, `README.md`
- **Depends on:** commits `0c26b3f`–`f9c6c90`.

## Goal

Replace the token dump with a real read-parse-print loop. The REPL should read one line,
run the lexer and parser, then print either the AST or the collected parse errors. Evaluation
arrives in chapter 3; for now the AST *is* the output.

## The loop

```go
func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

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

		io.WriteString(out, program.String())
		io.WriteString(out, "\n")
	}
}
```

Three properties matter:

- All output goes to `out`, not the global stdout. That is what makes the REPL testable with
  a `bytes.Buffer`.
- `continue` after errors skips printing a half-built tree.
- Parsing is per line. Multi-line functions and blocks will need a smarter reader later;
  this milestone deliberately keeps one line per program.

## Error output

```go
func printParserErrors(out io.Writer, errors []string) {
	io.WriteString(out, "Woops! We ran into some banana business here!\n")
	io.WriteString(out, " parser errors:\n")
	for _, msg := range errors {
		io.WriteString(out, "\t"+msg+"\n")
	}
}
```

The wording is the book's, adapted from Monkey to Banana. The important part is that every
message from `p.Errors()` is shown, one per line.

## Tests

```go
func TestStartParsesAndPrintsAST(t *testing.T) {
	in := strings.NewReader("let x = 5;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	want := ">> let x = 5;\n>> "
	if out.String() != want {
		t.Errorf("wrong output. want=%q, got=%q", want, out.String())
	}
}

func TestStartPrintsParserErrors(t *testing.T) {
	in := strings.NewReader("let = 5;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	if !strings.Contains(out.String(), "parser errors") {
		t.Errorf("expected parser errors, got=%q", out.String())
	}
}
```

The expected string ends with a second prompt because the loop prints the prompt **before**
checking whether input is exhausted. That trailing `>> ` is normal REPL behavior, not a bug.

## Session

```text
$ go run .
Hello xshubhamg, This is the Banana Programming Language!
Feel free to type in commands
>> let add = fn(x, y) { x + y; };
let add = fn(x, y) (x + y);
>> add(5, 10);
add(5, 10)
>> 1 + 2 * 3;
(1 + (2 * 3))
>> if (5 > 3) { true } else { false }
if(5 > 3) trueelse false
```

## Gotchas

- The output is the **debug** `String()` format from the AST package. It intentionally omits
  braces around function bodies and spacing in `if`, and it fully parenthesizes operators.
  Do not judge the language by this output; chapter 3 replaces it with evaluated values.
- `program.String()` on an empty program returns `""`, so an empty line prints just a
  newline. A real REPL would skip blank input.
- `bufio.Scanner` splits on newlines and has a default 64 KiB token limit. Fine for a REPL,
  worth remembering for script mode.
- The parser is recreated for every line. That is correct now; once evaluation exists, the
  environment must outlive the parser and be passed in.

## Checkpoint

1. Why does the REPL write to `out` instead of using `fmt.Println`?
2. Why is the parser recreated for each line, and what will have to move out of the loop in
   chapter 3?
3. What does a trailing `>> ` in the captured output mean?
