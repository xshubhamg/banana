# 07 — Evaluating literals and operators

- **Commit:** `49746d5 feat(evaluator): evaluate literals and operators`
- **Book:** §3.5 (pp. 110–125)
- **Files:** `evaluator/evaluator.go`, `evaluator/evaluator_test.go`
- **Depends on:** commit `45dbe8e`.

## Goal

Walk the AST and produce values. This commit covers the leaves and the operators:
integers, booleans, prefix `!`/`-`, and infix arithmetic/comparison. Statements, bindings and
functions come later.

## The signature

```go
func Eval(node ast.Node, env *object.Environment) object.Object
```

`Eval` is recursive: every sub-expression is another `ast.Node`, so the same function handles
operands, conditions and arguments. The `env` parameter is unused in this commit but present
from the start so later commits do not have to change every call site.

## Dispatch

```go
switch node := node.(type) {
case *ast.Program:
	return evalProgram(node, env)
case *ast.ExpressionStatement:
	return Eval(node.Expression, env)
case *ast.IntegerLiteral:
	return &object.Integer{Value: node.Value}
case *ast.Boolean:
	return nativeBoolToBooleanObject(node.Value)
case *ast.PrefixExpression:
	right := Eval(node.Right, env)
	return evalPrefixExpression(node.Operator, right)
case *ast.InfixExpression:
	left := Eval(node.Left, env)
	right := Eval(node.Right, env)
	return evalInfixExpression(node.Operator, left, right)
}
```

The type switch is the evaluator's whole architecture: one case per AST node. A `nil` return
means "this node produced no value" (used by `let` later).

## Program evaluation

```go
func evalProgram(program *ast.Program, env *object.Environment) object.Object {
	var result object.Object

	for _, statement := range program.Statements {
		result = Eval(statement, env)
	}

	return result
}
```

A program's value is the value of its **last** statement, like a REPL line. Error and return
handling will change this loop in the next commit.

## Shared singletons

```go
var (
	NULL  = &object.Null{}
	TRUE  = &object.Boolean{Value: true}
	FALSE = &object.Boolean{Value: false}
)

func nativeBoolToBooleanObject(input bool) *object.Boolean {
	if input {
		return TRUE
	}
	return FALSE
}
```

There are only two booleans, so allocating a new one per `true` is waste. Shared instances
also make `left == right` a valid boolean equality check later.

## Prefix operators

```go
func evalPrefixExpression(operator string, right object.Object) object.Object {
	switch operator {
	case "!":
		return evalBangOperatorExpression(right)
	case "-":
		return evalMinusPrefixOperatorExpression(right)
	default:
		return NULL
	}
}
```

`!` is truthiness negation:

```go
switch right {
case TRUE:
	return FALSE
case FALSE:
	return TRUE
case NULL:
	return TRUE
default:
	return FALSE
}
```

So `!5` is `false` and `!!5` is `true`: every non-null, non-false value is truthy. `-` only
accepts integers; anything else returns `NULL` at this stage (it becomes an error in the next
commit).

## Infix operators

Dispatch on the object types, not on Go types:

```go
if left.Type() == object.INTEGER_OBJ && right.Type() == object.INTEGER_OBJ {
	return evalIntegerInfixExpression(operator, left, right)
}
return NULL
```

Inside the integer case, every operator maps to one line:

```go
switch operator {
case "+":
	return &object.Integer{Value: leftVal + rightVal}
case "-":
	return &object.Integer{Value: leftVal - rightVal}
case "*":
	return &object.Integer{Value: leftVal * rightVal}
case "/":
	return &object.Integer{Value: leftVal / rightVal}
case "<":
	return nativeBoolToBooleanObject(leftVal < rightVal)
case ">":
	return nativeBoolToBooleanObject(leftVal > rightVal)
case "==":
	return nativeBoolToBooleanObject(leftVal == rightVal)
case "!=":
	return nativeBoolToBooleanObject(leftVal != rightVal)
default:
	return NULL
}
```

Note what is **not** here: no precedence logic. The parser already encoded precedence in the
shape of the tree. The evaluator only evaluates a node and its children — this is the payoff
of the Pratt parser.

## Tests

```go
func testEval(input string) object.Object {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	env := object.NewEnvironment()
	return Eval(program, env)
}
```

- `TestEvalIntegerExpression` — arithmetic, unary minus, parentheses, precedence:
  `{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50}`.
- `TestEvalBooleanExpression` — `<`, `>`, `==`, `!=` on integers.
- `TestBangOperator` — `!true`, `!false`, `!5`, `!!5`.

## Gotchas

- Go integer division truncates toward zero. Monkey inherits that; `5 / 2` is `2`. Document
  it rather than inventing float semantics.
- `!` treats `NULL` as false-y, but `NULL` cannot be typed directly yet — it appears from
  failed operations.
- At this commit unsupported operators return `NULL` silently. That is temporary; the next
  commit replaces those `NULL`s with error objects.
- `Eval` returns `nil` for unhandled nodes. Never assume a non-nil object without checking.

## Checkpoint

1. Why does the evaluator not need a precedence table?
2. What is the value of a program with several statements?
3. Why can `!5` be `false` while `!!5` is `true`?
