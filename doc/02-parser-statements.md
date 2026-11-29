# 02 — Parser skeleton, `let` and `return`

- **Commit:** `d8e744d feat(parser): parse let and return statements`
- **Book:** §2.4–2.5 (pp. 52–69)
- **Files:** `parser/parser.go`, `parser/parser_test.go`
- **Depends on:** the AST from commit `0c26b3f`.

## Goal

Turn the token stream into `ast.Statement`s. At this point only the two real statement types
exist — `let` and `return` — but the loop and dispatch must support expression statements too.

## Parser state: current and next token

A recursive-descent parser needs one token of lookahead. The struct keeps both:

```go
type Parser struct {
	l      *lexer.Lexer
	errors []string

	curToken  token.Token
	peekToken token.Token

	prefixParseFns map[token.TokenType]prefixParseFn
	infixParseFns  map[token.TokenType]infixParseFn
}
```

`New()` primes both by calling `nextToken()` **twice**. If it only called it once,
`curToken` would be the zero value and the parser would start on an empty token:

```go
func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l, errors: []string{}}
	p.prefixParseFns = make(map[token.TokenType]prefixParseFn)
	p.infixParseFns = make(map[token.TokenType]infixParseFn)

	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}
```

The two maps are empty in this commit. They are the extension points that the Pratt parser
fills in next.

## The main loop

```go
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	program.Statements = []ast.Statement{}

	for p.curToken.Type != token.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}

	return program
}
```

`stmt` can be `nil` when a parse function reports an error. Appending only non-nil
statements keeps a bad line from producing a tree full of holes.

## Dispatch

```go
func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.LET:
		return p.parseLetStatement()
	case token.RETURN:
		return p.parseReturnStatement()
	default:
		return p.parseExpressionStatement()
	}
}
```

Only two keywords are statements. Everything else is assumed to be an expression statement
and handed to the (not yet implemented) expression parser.

## `let`

```go
func (p *Parser) parseLetStatement() *ast.LetStatement {
	stmt := &ast.LetStatement{Token: p.curToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}
```

`expectPeek` is the workhorse: it advances only if the next token has the expected type,
otherwise records an error and reports failure.

```go
func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}
```

`return` is the same shape without a name or `=`:

```go
func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	stmt := &ast.ReturnStatement{Token: p.curToken}
	p.nextToken()
	stmt.ReturnValue = p.parseExpression(LOWEST)
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return stmt
}
```

## Expression statements and optional semicolons

```go
func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}
	stmt.Expression = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}
```

The semicolon is optional on purpose: `5 + 5` typed into the REPL must parse without one.

The precedence constants are introduced here even though `parseExpression` is still a stub:

```go
const (
	_ int = iota
	LOWEST
	EQUALS      // ==
	LESSGREATER // > or <
	SUM         // +
	PRODUCT     // *
	PREFIX      // -X or !X
	CALL        // myFunction(X)
)
```

At this commit `parseExpression` only looks up a prefix function and returns `nil`, because
no tokens are registered yet. That is enough for `let x = 5;` tests that check statement
structure but not the value.

## Tests

`parser_test.go` adds:

- `TestLetStatements` — parse three `let`s, assert name and token.
- `TestReturnStatements` — parse three `return`s, assert token type.
- `checkParserErrors` — a shared helper that prints every collected error and fails the test.
  Every later parser test calls it immediately after `ParseProgram()`.

```go
func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()
	if len(errors) == 0 {
		return
	}
	t.Errorf("parser has %d errors", len(errors))
	for _, msg := range errors {
		t.Errorf("parser error: %q", msg)
	}
	t.FailNow()
}
```

## Gotchas

- **Never advance past your expression.** A parse function starts with `curToken` on the
  token it owns and must leave `curToken` on the last token of what it parsed. Moving one
  token too far silently swallows the next construct.
- `expectPeek` is for required tokens; `peekTokenIs` + `nextToken` is for optional ones
  (like the semicolon).
- Errors are collected, not panicked. A malformed line yields `nil` statements plus a list
  of messages the REPL can print.
- `parseExpression` returning `nil` is the correct intermediate state — do not add
  "no prefix function" errors until the prefix functions exist, or valid programs will
  start reporting errors.

## Checkpoint

1. Why does `New()` call `nextToken()` twice?
2. What is the difference between `expectPeek` and `peekTokenIs`?
3. Why is the semicolon optional after an expression statement?
