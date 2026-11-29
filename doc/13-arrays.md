# 13 — Arrays, the index operator, and array builtins

- **Commit:** `8686c4a feat: add arrays, index expressions and array builtins`
- **Book:** §4.4 (pp. 164–180)
- **Files:** `token/token.go`, `lexer/lexer.go`, `ast/ast.go`, `parser/parser.go`, `object/object.go`, `evaluator/evaluator.go`, `evaluator/builtins.go`
- **Depends on:** commits `95fea6e`, `0d6be55`.

## Goal

Add ordered, heterogeneous arrays with literal syntax `[1, "two", fn(x) { x }]`, element
access `arr[i]`, and the helpers `first`, `last`, `rest`, `push` (plus `len` for arrays).

## Lexer and AST

Two tokens, `[` and `]`, plus two nodes:

```go
type ArrayLiteral struct {
	Token    token.Token
	Elements []Expression
}

type IndexExpression struct {
	Token token.Token
	Left  Expression
	Index Expression
}
```

`IndexExpression.String()` wraps itself in parentheses: `(myArray[1])`. That makes index
precedence visible in the string-based precedence tests.

## Parsing lists: reuse pays off

Chapter 2 already generalized call arguments into:

```go
func (p *Parser) parseExpressionList(end token.TokenType) []ast.Expression
```

Array literals are the same comma-separated list with `]` as the terminator:

```go
p.registerPrefix(token.LBRACKET, p.parseArrayLiteral)
```

```go
func (p *Parser) parseArrayLiteral() ast.Expression {
	array := &ast.ArrayLiteral{Token: p.curToken}
	array.Elements = p.parseExpressionList(token.RBRACKET)
	return array
}
```

## `[` is also infix

The same token starts a literal and indexes an existing value. Position decides which
function runs:

```go
p.registerPrefix(token.LBRACKET, p.parseArrayLiteral)
p.registerInfix(token.LBRACKET, p.parseIndexExpression)
```

```go
func (p *Parser) parseIndexExpression(left ast.Expression) ast.Expression {
	exp := &ast.IndexExpression{Token: p.curToken, Left: left}

	p.nextToken()
	exp.Index = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RBRACKET) {
		return nil
	}

	return exp
}
```

`INDEX` is the **last** constant in the precedence block, which gives it the highest value:

```go
const (
	_ int = iota
	LOWEST
	EQUALS
	LESSGREATER
	SUM
	PRODUCT
	PREFIX
	CALL
	INDEX
)

var precedences = map[token.TokenType]int{
	// ...
	token.LBRACKET: INDEX,
}
```

That is why `a * b[2]` parses as `a * (b[2])` and `add(a * b[2], ...)` passes the indexed
value, not the index, as the argument.

## Arrays at runtime

```go
type Array struct {
	Elements []Object
}

func (ao *Array) Type() ObjectType { return ARRAY_OBJ }
```

Go slices do all the work; `Inspect()` joins element `Inspect()` calls with `, `.

```go
case *ast.ArrayLiteral:
	elements := evalExpressions(node.Elements, env)
	if len(elements) == 1 && isError(elements[0]) {
		return elements[0]
	}
	return &object.Array{Elements: elements}
```

## Indexing

```go
case *ast.IndexExpression:
	left := Eval(node.Left, env)
	if isError(left) {
		return left
	}
	index := Eval(node.Index, env)
	if isError(index) {
		return index
	}
	return evalIndexExpression(left, index)
```

```go
func evalIndexExpression(left, index object.Object) object.Object {
	switch {
	case left.Type() == object.ARRAY_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalArrayIndexExpression(left, index)
	default:
		return newError("index operator not supported: %s", left.Type())
	}
}

func evalArrayIndexExpression(array, index object.Object) object.Object {
	arrayObject := array.(*object.Array)
	idx := index.(*object.Integer).Value
	max := int64(len(arrayObject.Elements) - 1)

	if idx < 0 || idx > max {
		return NULL
	}

	return arrayObject.Elements[idx]
}
```

Out-of-bounds reads return `null`, not an error — a deliberate language choice. Note the
`max` computation: for an empty array it is `-1`, so every index is out of range without a
special case.

## Builtins

`len` gains an array case. The new functions follow a fixed shape: check arity, check type,
then operate.

```go
"rest": &object.Builtin{
	Fn: func(args ...object.Object) object.Object {
		// arity + type checks ...
		arr := args[0].(*object.Array)
		length := len(arr.Elements)
		if length > 0 {
			newElements := make([]object.Object, length-1, length-1)
			copy(newElements, arr.Elements[1:length])
			return &object.Array{Elements: newElements}
		}
		return NULL
	},
},
```

`push` allocates `length+1`, copies, appends. `rest` and `push` never mutate the input array:
Monkey arrays are immutable, so `let b = push(a, 5)` leaves `a` untouched.

## Tests

- Parser: `[1, 2 * 2, 3 + 3]`, `myArray[1 + 1]`, and two precedence cases mixing `*`,
  calls and indexing.
- Evaluator: array literal contents, all index cases including `[1, 2, 3][3]` and `[-1]`
  returning `null`, index by variable and by expression.
- Builtins: `len([1,2,3])`, `first`, `last`, `rest` (returns a new array), `push`
  (preserves the old array), plus arity/type errors.

## Gotchas

- `rest([])` and `first([])` return `null`; `push([], 1)` works.
- There is no slice syntax. `rest` makes a copy; the original is never changed.
- The parser does not know that an index should be an integer. `arr["x"]` parses fine and
  fails in the evaluator with `index operator not supported: ARRAY`.
- Array `Inspect()` prints element values without quotes, so `["a"]` prints `[a]`.
- `INDEX` must stay last in the precedence block. Inserting a new constant after it would
  silently lower index precedence.

## Checkpoint

1. How does one token, `[`, serve both array literals and indexing?
2. Why is `INDEX` defined last with `iota`, and what breaks if it is not?
3. What does `[1, 2, 3][-1]` return, and why is that safe?
