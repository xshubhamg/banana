# 03 — Pratt parsing: identifiers, literals, prefix and infix

- **Commit:** `97dc6cc feat(parser): parse expressions with pratt precedence`
- **Book:** §2.6–2.7 (pp. 69–100)
- **Files:** `parser/parser.go`, `parser/parser_test.go`
- **Depends on:** commit `d8e744d`.

## Goal

Parse expressions with the right precedence and associativity. `1 + 2 * 3` must become
`1 + (2 * 3)`, and `a - b - c` must become `(a - b) - c` (left-associative), without a
separate grammar rule for every operator.

## The Pratt idea

Every token type gets up to two parsing functions:

- a **prefix** function, called when the token starts an expression (`5`, `-x`, `!ok`, `(…)`);
- an **infix** function, called when the token sits between two expressions (`a + b`,
  `a == b`). It receives the already-parsed left side.

```go
type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)
```

They are stored in two maps keyed by token type, filled in `New()`:

```go
p.registerPrefix(token.IDENT, p.parseIdentifier)
p.registerPrefix(token.INT, p.parseIntegerLiteral)
p.registerPrefix(token.BANG, p.parsePrefixExpression)
p.registerPrefix(token.MINUS, p.parsePrefixExpression)
p.registerPrefix(token.TRUE, p.parseBoolean)
p.registerPrefix(token.FALSE, p.parseBoolean)
p.registerPrefix(token.LPAREN, p.parseGroupedExpression)

p.registerInfix(token.PLUS, p.parseInfixExpression)
p.registerInfix(token.MINUS, p.parseInfixExpression)
p.registerInfix(token.SLASH, p.parseInfixExpression)
p.registerInfix(token.ASTERISK, p.parseInfixExpression)
p.registerInfix(token.EQ, p.parseInfixExpression)
p.registerInfix(token.NOT_EQ, p.parseInfixExpression)
p.registerInfix(token.LT, p.parseInfixExpression)
p.registerInfix(token.GT, p.parseInfixExpression)
```

The maps are what makes the parser table-driven: adding `%` later is one token constant and
one `registerInfix` line, not a new branch in a giant switch.

## Precedence table

```go
var precedences = map[token.TokenType]int{
	token.EQ:       EQUALS,
	token.NOT_EQ:   EQUALS,
	token.LT:       LESSGREATER,
	token.GT:       LESSGREATER,
	token.PLUS:     SUM,
	token.MINUS:    SUM,
	token.SLASH:    PRODUCT,
	token.ASTERISK: PRODUCT,
}
```

Missing tokens default to `LOWEST` through `peekPrecedence` / `curPrecedence`.

## The core loop

```go
func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}
	leftExp := prefix()

	for !p.peekTokenIs(token.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}

		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}
```

Two details do all the work:

1. The loop continues only while the **next** operator binds tighter than the precedence
   passed in. A nested call with a higher bound stops earlier and returns its sub-expression.
2. The comparison is strict `<`. An operator of *equal* precedence is not consumed, so the
   outer loop handles it — that is what makes `a - b - c` left-associative.

## The nodes

```go
func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}

	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		msg := fmt.Sprintf("could not parse %q as integer", p.curToken.Literal)
		p.errors = append(p.errors, msg)
		return nil
	}

	lit.Value = value
	return lit
}
```

`ParseInt` with base `0` lets the lexer's literal be reused for future `0x`/`0o` support
without changing the parser.

Prefix operators recurse with `PREFIX` precedence so `-a * b` is `(-a) * b`, not `-(a * b)`:

```go
func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.PrefixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
	}
	p.nextToken()
	expression.Right = p.parseExpression(PREFIX)
	return expression
}
```

Infix operators capture their own precedence before recursing, so the right side stops at any
operator of lower or equal precedence:

```go
func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expression := &ast.InfixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}
	precedence := p.curPrecedence()
	p.nextToken()
	expression.Right = p.parseExpression(precedence)
	return expression
}
```

Booleans are literals: `p.curTokenIs(token.TRUE)` decides the value. Grouped expressions
parse a full expression and require the closing `)`:

```go
func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()
	exp := p.parseExpression(LOWEST)
	if !p.expectPeek(token.RPAREN) {
		return nil
	}
	return exp
}
```

A token that cannot start an expression now records an error instead of failing silently:

```go
func (p *Parser) noPrefixParseFnError(t token.TokenType) {
	msg := fmt.Sprintf("no prefix parse function for %s found", t)
	p.errors = append(p.errors, msg)
}
```

## Tests

Three layers:

1. **Prefix table** — `!5`, `-15`, `!true`, `!false`: check operator and right operand.
2. **Infix table** — every operator, including booleans: check left, operator, right.
3. **Precedence table** — parse an input and compare `program.String()` to the fully
   parenthesized expected form:

```go
{"a + b * c + d / e - f", "(((a + (b * c)) + (d / e)) - f)"},
{"5 > 4 == 3 < 4", "((5 > 4) == (3 < 4))"},
{"1 + (2 + 3) + 4", "((1 + (2 + 3)) + 4)"},
{"-(5 + 5)", "(-(5 + 5))"},
```

Shared helpers (`testLiteralExpression`, `testInfixExpression`, `testIdentifier`,
`testIntegerLiteral`, `testBooleanLiteral`) keep the tables short and produce readable
failures.

## Gotchas

- `parseExpression` must leave `curToken` on the last token of the expression. The loop and
  every infix function rely on that contract.
- The loop stops at `;` even if a hypothetical infix function existed for it. Without that
  check, statement boundaries would be consumed as operators.
- Grouped expressions do not create a node. `(1 + 2)` and `1 + 2` produce the same AST; the
  parentheses only influence parsing.
- `-` is both prefix and infix. The map lookup is positional, so both registrations coexist.
- Integer parse failures are parser errors, not panics.

## Checkpoint

1. Walk through `a + b * c`: which precedence value is passed to the recursive
   `parseExpression` call, and why does it stop before `+`?
2. Why is the loop condition `<` and not `<=`?
3. What does the parser return for `(5 + 5) * 2`, and where did the parentheses go?
