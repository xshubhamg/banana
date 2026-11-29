# Banana — implementation notes

Study notes for `~/dev/systems/banana`, written while following
*Writing an Interpreter in Go* (Thorsten Ball, 2017).

One file per chapter commit, in order. Each note covers:

1. the goal of the commit,
2. the idea from the book,
3. the actual code with snippets,
4. the tests that lock the behavior in,
5. gotchas, and a short checkpoint to answer from memory.

Read the note **after** finishing the chapter, answer the checkpoint questions, then close
the book and rebuild the feature from scratch (INDEX rule).

## Chapter 2 — Parsing

| Note | Commit | Book | Topic |
|---|---|---|---|
| [01-ast-nodes.md](01-ast-nodes.md) | `0c26b3f` | §2.3–2.4, pp. 31–52 | AST nodes, marker interfaces, `String()` |
| [02-parser-statements.md](02-parser-statements.md) | `d8e744d` | §2.4–2.5, pp. 52–69 | parser skeleton, `let`, `return` |
| [03-pratt-expressions.md](03-pratt-expressions.md) | `97dc6cc` | §2.6–2.7, pp. 69–100 | Pratt parser, precedence, prefix/infix |
| [04-if-functions-calls.md](04-if-functions-calls.md) | `f9c6c90` | §2.8, pp. 77–100 | `if/else`, `fn`, calls |
| [05-repl.md](05-repl.md) | `35d5ccb` | §2.9, pp. 100–102 | read-parse-print loop, errors |

## Chapter 3 — Evaluation

| Note | Commit | Book | Topic |
|---|---|---|---|
| [06-objects-environment.md](06-objects-environment.md) | `45dbe8e` | §3.1–3.4, pp. 103–110 | object system, environment |
| [07-evaluator-core.md](07-evaluator-core.md) | `49746d5` | §3.5, pp. 110–125 | literals, prefix/infix operators |
| [08-conditionals-errors.md](08-conditionals-errors.md) | `499deb1` | §3.6–3.8, pp. 125–136 | `if`, `return`, error objects |
| [09-functions-closures.md](09-functions-closures.md) | `644cd29` | §3.9–3.11, pp. 136–151 | bindings, calls, closures |
| [10-repl-eval.md](10-repl-eval.md) | `6183526` | REPL wiring | evaluate lines, keep env |

## Chapter 4 — Extending the Interpreter

| Note | Commit | Book | Topic |
|---|---|---|---|
| [11-strings.md](11-strings.md) | `95fea6e` | §4.1–4.2, pp. 152–159 | string literals, concatenation |
| [12-builtins.md](12-builtins.md) | `0d6be55` | §4.3, pp. 160–164 | builtin objects, `len` |
| [13-arrays.md](13-arrays.md) | `8686c4a` | §4.4, pp. 164–180 | arrays, index operator, array builtins |
| [14-hashes.md](14-hashes.md) | `9ee16c2` | §4.5, pp. 181–197 | hash literals, `HashKey`, `Hashable` |
| [15-finale-puts.md](15-finale-puts.md) | `c7c90fc` | §4.6, pp. 198–199 | `puts`, finished language |
| [16-scripts-examples.md](16-scripts-examples.md) | `c991d6d` | INDEX DoD | file mode, six example programs |

Current status: **the book is complete.** All four chapters are implemented and tested;
`go test ./...` and `go vet ./...` pass; the REPL evaluates and six example programs run via
`go run . examples/<name>.banana`.

Next milestone is no longer in this repo: move to **`systems/voiddb`**,
*Build Your Own Database From Scratch*, chapter 2.4 (B-tree) onward.

## Chapter 1 recap — Lexing (commits `979976e`–`3daa3be`)

Chapter 1 predates these notes, so here is the short version.

**Tokens** (`token/token.go`) are a `TokenType` string plus a literal. Two-character
operators are single token types (`==`, `!=`), and keywords are resolved by a map so the
lexer does not need a branch per keyword:

```go
var keywords = map[string]TokenType{
	"fn": FUNCTION, "let": LET, "true": TRUE,
	"false": FALSE, "if": IF, "else": ELSE, "return": RETURN,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
```

**Lexer state** (`lexer/lexer.go`) is the input string plus `position`, `readPosition` and
the current byte `ch`. `readChar()` is the only place that advances:

```go
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
}
```

Byte `0` doubles as the EOF sentinel. `readIdentifier` and `readNumber` take a slice from
the input using the start position, then `NextToken` dispatches on `ch`:

```go
switch l.ch {
case '=':
	if l.peekChar() == '=' {
		ch := l.ch
		l.readChar()
		tok = token.Token{Type: token.EQ, Literal: string(ch) + string(l.ch)}
	} else {
		tok = newToken(token.ASSIGN, l.ch)
	}
// ...
default:
	if isLetter(l.ch) {
		tok.Literal = l.readIdentifier()
		tok.Type = token.LookupIdent(tok.Literal)
		return tok
	} else if isDigit(l.ch) {
		tok.Type = token.INT
		tok.Literal = l.readNumber()
		return tok
	}
	tok = newToken(token.ILLEGAL, l.ch)
}
```

`skipWhitespace` runs before the switch; `NextToken` is the only public entry point. The
table-driven `TestNextToken` in `lexer/lexer_test.go` is the model every later test follows:
input string in, token list out, compare type and literal.

What chapter 1 deliberately does **not** have: `[` `]` `:` and string literals. Those tokens
arrive with arrays, hashes and strings in chapter 4, together with the parser support.

## Conventions used in this repo

- Module is `banana`, so imports are `banana/token`, `banana/ast`, … instead of `monkey/...`.
- One commit per book step, subject format `feat(area): ...`.
- Parser tests always call `checkParserErrors` right after `ParseProgram`.
- `ast.String()` is a debug format with full parentheses; do not use it as user-facing output.
