# 01 — AST nodes and `String()` methods

- **Commit:** `0c26b3f feat(ast): add parser nodes and string methods`
- **Book:** §2.3–2.4 (pp. 31–52)
- **Files:** `ast/ast.go`, `ast/ast_test.go`
- **Prerequisite:** lexer (`token`, `lexer`) already produces a token stream.

## Goal

The parser's output is not a value — it is a tree that *represents the program*. Before
writing any parsing logic, define every node the parser can produce and give each node a
`String()` method so tests can compare trees as plain text.

## Two interfaces and a split

```go
type Node interface {
	TokenLiteral() string
	String() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}
```

`statementNode()` and `expressionNode()` are empty marker methods. They exist only so the
compiler enforces the distinction: a `*ast.LetStatement` can go into `[]ast.Statement` but
not into `[]ast.Expression`. That distinction is the whole reason `ExpressionStatement`
exists — it wraps an expression so it can satisfy `Statement`.

## Node inventory

| Node | Shape in source | Notes |
|---|---|---|
| `Program` | list of statements | root |
| `LetStatement` | `let x = <expr>;` | holds `Name *Identifier`, `Value Expression` |
| `ReturnStatement` | `return <expr>;` | |
| `ExpressionStatement` | `<expr>;` | adapter from expression to statement |
| `Identifier` | `foobar` | `Value string` is **exported** |
| `IntegerLiteral` | `5` | `Value int64` |
| `Boolean` | `true`, `false` | `Value bool` |
| `PrefixExpression` | `-5`, `!true` | `Operator`, `Right` |
| `InfixExpression` | `a + b` | `Left`, `Operator`, `Right` |
| `IfExpression` | `if (c) { ... } else { ... }` | `if` is an expression, not a statement |
| `BlockStatement` | `{ ... }` | body of `if`/`fn` |
| `FunctionLiteral` | `fn(x, y) { ... }` | parameters are `[]*Identifier` |
| `CallExpression` | `add(1, 2)` | `Function Expression`, `Arguments []Expression` |

## Why `String()` matters

Parser tests should not walk the tree by hand for every case. If every node knows how to
print itself, a test can assert:

```go
program.String() == "((1 + (2 * 3)) * 4)"
```

The format deliberately adds parentheses around every expression so precedence bugs are
visible. `Program.String()` just concatenates its statements:

```go
func (p *Program) String() string {
	var out bytes.Buffer
	for _, s := range p.Statements {
		out.WriteString(s.String())
	}
	return out.String()
}
```

And an infix node prints its structure, not its result:

```go
func (ie *InfixExpression) String() string {
	var out bytes.Buffer
	out.WriteString("(")
	out.WriteString(ie.Left.String())
	out.WriteString(" " + ie.Operator + " ")
	out.WriteString(ie.Right.String())
	out.WriteString(")")
	return out.String()
}
```

## The test

`ast/ast_test.go` builds one `let` node by hand and checks the printed form:

```go
if program.String() != "let myVar = anotherVar;" {
	t.Errorf("program.String() wrong. got=%q", program.String())
}
```

This is the seed of every later parser test: build input → parse → compare string.

## Gotchas

- `Identifier.Value` must be exported. The earlier stub had `value`; the parser needs to
  construct identifiers from outside the package.
- `LetStatement.Value` and `ReturnStatement.ReturnValue` can be `nil` when parsing partially
  fails, so their `String()` methods nil-check.
- `String()` is a **debug format**, not a pretty-printer. It prints `fn(x) (x + y)` without
  body braces and `if(x > y) xy` without spaces. That is expected and keeps tests simple;
  a real formatter would be a separate concern.
- `TokenLiteral()` returns the literal of the node's first token (`"let"`, `"return"`, the
  identifier text, the operator, …). The REPL and tests rely on it.

## Checkpoint

1. Why can't `*Identifier` be appended to `[]ast.Statement` directly?
2. Why does `String()` print fully parenthesized expressions?
3. Which node wraps `5 + 5;` so it can be a statement?
