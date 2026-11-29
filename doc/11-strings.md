# 11 — String literals and concatenation

- **Commit:** `95fea6e feat: add string literals and concatenation`
- **Book:** §4.1–4.2 (pp. 152–159)
- **Files:** `token/token.go`, `lexer/lexer.go`, `ast/ast.go`, `parser/parser.go`, `object/object.go`, `evaluator/evaluator.go`
- **Depends on:** chapter 3.

## Goal

Add strings as a first-class value: `"text"` literals, binding, arguments, returns and `+`
concatenation. Nothing else — no escapes, no indexing, no comparison.

## Lexer: one token per literal

If the lexer emitted `"`, `hello`, `"` as three tokens, the parser would need string state.
Instead the whole literal becomes one `token.STRING`, exactly like `token.INT`:

```go
case '"':
	tok.Type = token.STRING
	tok.Literal = l.readString()
```

```go
func (l *Lexer) readString() string {
	position := l.position + 1
	for {
		l.readChar()
		if l.ch == '"' || l.ch == 0 {
			break
		}
	}
	return l.input[position:l.position]
}
```

`position + 1` skips the opening quote. The slice ends at `l.position`, which is the closing
quote, so the quotes are not part of the literal. `0` (EOF) also ends the loop, so an
unterminated string runs to the end of input instead of looping forever.

## AST and parser

```go
type StringLiteral struct {
	Token token.Token
	Value string
}
```

```go
p.registerPrefix(token.STRING, p.parseStringLiteral)
```

```go
func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}
```

Strings are expressions, so they can appear anywhere an expression can: `let`, call arguments,
`if` conditions, array elements (once arrays exist).

## Object and evaluator

```go
type String struct {
	Value string
}

func (s *String) Type() ObjectType { return STRING_OBJ }
func (s *String) Inspect() string  { return s.Value }
```

```go
case *ast.StringLiteral:
	return &object.String{Value: node.Value}
```

`Inspect()` returns the raw text, so the REPL prints `Hello World!` without quotes.

## Concatenation

`+` is the only supported string operator. The branch must come before the generic `==`
comparison, otherwise `"a" + "b"` would be handled by the wrong rule:

```go
if left.Type() == object.STRING_OBJ && right.Type() == object.STRING_OBJ {
	return evalStringInfixExpression(operator, left, right)
}
```

```go
func evalStringInfixExpression(operator string, left, right object.Object) object.Object {
	if operator != "+" {
		return newError("unknown operator: %s %s %s",
			left.Type(), operator, right.Type())
	}

	leftVal := left.(*object.String).Value
	rightVal := right.(*object.String).Value
	return &object.String{Value: leftVal + rightVal}
}
```

## Tests

- Lexer: `"foobar"` and `"foo bar"` each produce one `token.STRING` (whitespace is fine).
- Parser: `"hello world";` produces `*ast.StringLiteral` with the right `Value`.
- Evaluator: literal, `"Hello" + " " + "World!"`, and `"Hello" - "World"` →
  `unknown operator: STRING - STRING`.

## Gotchas

- **No escape sequences.** `"a\"b"` ends at the second quote. The book leaves this as an
  exercise; keep it in mind before writing strings with quotes or newlines.
- Length is in bytes (`len(arg.Value)`), not runes. Multi-byte UTF-8 characters count more
  than once.
- String equality is not implemented. `"a" == "a"` returns an unknown-operator error because
  the string branch only supports `+`.
- `StringLiteral.String()` returns the raw literal without quotes. That keeps AST tests
  readable but means hash/array debug output loses quoting.

## Checkpoint

1. Why is a string one token instead of three?
2. What happens to `"unterminated` at end of input?
3. Why must the string branch be checked before the general `==` branch?
