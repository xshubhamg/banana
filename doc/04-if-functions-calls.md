# 04 — `if`, function literals and calls

- **Commit:** `f9c6c90 feat(parser): parse if expressions, function literals and calls`
- **Book:** §2.8 (pp. 77–100)
- **Files:** `parser/parser.go`, `parser/parser_test.go`
- **Depends on:** commit `97dc6cc`.

## Goal

Add the three remaining expression forms from chapter 2:

- `if (condition) { ... } else { ... }`
- `fn(x, y) { ... }`
- `add(1, 2 * 3)`

All three are expressions, not statements. They produce values, so they can appear on the
right side of `let`, as call arguments, or inside another `if`.

## `if` as an expression

```go
func (p *Parser) parseIfExpression() ast.Expression {
	expression := &ast.IfExpression{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	p.nextToken()
	expression.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	expression.Consequence = p.parseBlockStatement()

	if p.peekTokenIs(token.ELSE) {
		p.nextToken()
		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		expression.Alternative = p.parseBlockStatement()
	}

	return expression
}
```

The grammar is rigid: parentheses around the condition and braces around both branches are
required. `else` is optional, and there is no `else if` special case — an `else` block can
contain another `if` expression, which gives the same effect.

## Parsing a block

```go
func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	block := &ast.BlockStatement{Token: p.curToken}
	block.Statements = []ast.Statement{}

	p.nextToken()

	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}

	return block
}
```

`curToken` starts on `{`. The first `nextToken()` moves inside the block; the loop parses
until `}` or EOF. Checking EOF as well as `}` prevents an unterminated block from looping
forever.

## Function literals

```go
func (p *Parser) parseFunctionLiteral() ast.Expression {
	lit := &ast.FunctionLiteral{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}
	lit.Parameters = p.parseFunctionParameters()

	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	lit.Body = p.parseBlockStatement()

	return lit
}
```

Parameters are identifiers only, separated by commas. The empty case is handled before the
first `nextToken()`:

```go
func (p *Parser) parseFunctionParameters() []*ast.Identifier {
	identifiers := []*ast.Identifier{}

	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return identifiers
	}

	p.nextToken()
	ident := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	identifiers = append(identifiers, ident)

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		p.nextToken()
		ident := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
		identifiers = append(identifiers, ident)
	}

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return identifiers
}
```

The two `nextToken()` calls in the loop are easy to get wrong: the first consumes the comma,
the second lands on the next identifier.

## Calls: `(` in infix position

`(` is already registered as a **prefix** function (grouped expression). Now it is also
registered as an **infix** function for calls:

```go
p.registerPrefix(token.LPAREN, p.parseGroupedExpression)
p.registerInfix(token.LPAREN, p.parseCallExpression)
```

`CALL` is the highest precedence, so a call binds tighter than any operator:

```go
token.LPAREN: CALL,
```

```go
func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	exp := &ast.CallExpression{Token: p.curToken, Function: function}
	exp.Arguments = p.parseExpressionList(token.RPAREN)
	return exp
}

func (p *Parser) parseExpressionList(end token.TokenType) []ast.Expression {
	list := []ast.Expression{}

	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}
```

Arguments are full expressions parsed at `LOWEST`, so commas bound them naturally and nested
calls work. `parseExpressionList` is generic over the closing token, which makes it reusable
for arrays later in chapter 4.

## Tests

- `TestIfExpression` / `TestIfElseExpression` — condition, consequence, optional alternative.
- `TestFunctionLiteralParsing` — two parameters and a body expression.
- `TestFunctionParameterParsing` — `fn()`, `fn(x)`, `fn(x, y, z)`.
- `TestCallExpressionParsing` — `add(1, 2 * 3, 4 + 5)`, checking each argument node.
- `TestCallExpressionParameterParsing` — zero, one and several arguments.
- Precedence additions:

```go
{"a + add(b * c) + d", "((a + add((b * c))) + d)"},
{"add(a, b, 1, 2 * 3, 4 + 5, add(6, 7 * 8))",
	"add(a, b, 1, (2 * 3), (4 + 5), add(6, (7 * 8)))"},
{"add(a + b + c * d / f + g)", "add((((a + b) + ((c * d) / f)) + g))"},
```

## Gotchas

- `if` and `fn` are registered as **prefix** functions only. There is no infix form and no
  statement form.
- A trailing comma in a parameter or argument list is a parse error in Monkey, even though
  many modern languages allow it.
- `parseExpressionList` returns `nil` on a missing `)`, which makes the surrounding call
  node have `nil` arguments. Tests catch this through `checkParserErrors`.
- The `else` branch is stored in `Alternative`; a missing `else` leaves it `nil`, and
  `IfExpression.String()` checks that.
- The body of `fn` and both branches of `if` are `*ast.BlockStatement`, which is a statement
  container — even though `if`/`fn` themselves are expressions.

## Checkpoint

1. Why is `(` registered twice, and what decides which function runs?
2. Why does `parseBlockStatement` check for EOF in addition to `}`?
3. How does `add(1, 2 * 3)` keep the comma from being parsed as part of `2 * 3`?
