# 08 — Conditionals, returns and errors

- **Commit:** `499deb1 feat(evaluator): evaluate conditionals, returns and errors`
- **Book:** §3.6–3.8 (pp. 125–136)
- **Files:** `object/object.go`, `evaluator/evaluator.go`, `evaluator/evaluator_test.go`
- **Depends on:** commit `49746d5`.

## Goal

Add control flow and failure semantics:

- `if` evaluates a condition and one branch, and yields `null` when there is no `else`;
- `return` stops the current block and carries a value upward;
- invalid operations produce an `Error` object that travels to the top instead of being
  silently ignored.

## Two new objects

```go
type ReturnValue struct{ Value Object }

func (rv *ReturnValue) Type() ObjectType { return RETURN_VALUE_OBJ }
func (rv *ReturnValue) Inspect() string  { return rv.Value.Inspect() }

type Error struct{ Message string }

func (e *Error) Type() ObjectType { return ERROR_OBJ }
func (e *Error) Inspect() string  { return "ERROR: " + e.Message }
```

`ReturnValue` is a wrapper, not a user-visible value. It exists so a `return` inside a nested
block can escape the block without being confused with an ordinary expression result.

## Stopping a block

```go
func evalBlockStatement(block *ast.BlockStatement, env *object.Environment) object.Object {
	var result object.Object

	for _, statement := range block.Statements {
		result = Eval(statement, env)

		if result != nil {
			rt := result.Type()
			if rt == object.RETURN_VALUE_OBJ || rt == object.ERROR_OBJ {
				return result
			}
		}
	}

	return result
}
```

The block evaluates statements until one produces a return or an error, then returns it
untouched. The enclosing construct decides what to do: `evalProgram` unwraps a return,
`applyFunction` (next note) unwraps it at the call boundary, and errors keep traveling.

`evalProgram` gets the same treatment:

```go
switch result := result.(type) {
case *object.ReturnValue:
	return result.Value
case *object.Error:
	return result
}
```

At top level a `return 10;` simply yields `10`.

## Errors instead of `NULL`

```go
func newError(format string, a ...interface{}) *object.Error {
	return &object.Error{Message: fmt.Sprintf(format, a...)}
}

func isError(obj object.Object) bool {
	if obj != nil {
		return obj.Type() == object.ERROR_OBJ
	}
	return false
}
```

Every place that previously returned `NULL` for "don't know" now returns a specific error:

| Situation | Message |
|---|---|
| unknown prefix operator | `unknown operator: <op><TYPE>` |
| `-` on non-integer | `unknown operator: -<TYPE>` |
| operands of different types | `type mismatch: <T1> <op> <T2>` |
| same type, unsupported operator | `unknown operator: <T1> <op> <T2>` |

## Propagating errors

Creating an error is not enough; evaluation has to stop. Every recursive `Eval` call checks:

```go
case *ast.PrefixExpression:
	right := Eval(node.Right, env)
	if isError(right) {
		return right
	}
	return evalPrefixExpression(node.Operator, right)

case *ast.InfixExpression:
	left := Eval(node.Left, env)
	if isError(left) {
		return left
	}
	right := Eval(node.Right, env)
	if isError(right) {
		return right
	}
	return evalInfixExpression(node.Operator, left, right)

case *ast.ReturnStatement:
	val := Eval(node.ReturnValue, env)
	if isError(val) {
		return val
	}
	return &object.ReturnValue{Value: val}
```

Without these checks, `5 + true; 5;` would report an error but then keep evaluating and return
`5`. The test suite asserts the error survives to the top.

## `if` as an expression

```go
func evalIfExpression(ie *ast.IfExpression, env *object.Environment) object.Object {
	condition := Eval(ie.Condition, env)
	if isError(condition) {
		return condition
	}

	if isTruthy(condition) {
		return Eval(ie.Consequence, env)
	} else if ie.Alternative != nil {
		return Eval(ie.Alternative, env)
	}

	return NULL
}
```

Truthiness is deliberately simple:

```go
func isTruthy(obj object.Object) bool {
	switch obj {
	case NULL:
		return false
	case TRUE:
		return true
	case FALSE:
		return false
	default:
		return true
	}
}
```

Only `false` and `null` are false-y; `0` and `""` (once strings exist) are truthy.

## Boolean equality

Integers are compared by value inside `evalIntegerInfixExpression`. Booleans and null are
compared by identity:

```go
if operator == "==" {
	return nativeBoolToBooleanObject(left == right)
}

if operator == "!=" {
	return nativeBoolToBooleanObject(left != right)
}
```

This works only because `TRUE`, `FALSE` and `NULL` are singletons. If the evaluator allocated
a fresh `Boolean` for every `true`, `true == true` would be false.

## Tests

- `TestIfElseExpressions` — truthy/false-y conditions, missing `else` yields `null`,
  `if (1) { 10 }` is `10`.
- `TestReturnStatements` — top-level return, return in nested blocks, code after return
  ignored.
- `TestErrorHandling` — type mismatches, unknown operators, and errors inside `if` and
  nested blocks.

## Gotchas

- `evalBlockStatement` must check `result != nil` before calling `Type()`. A `let` statement
  returns `nil`; calling `Type()` on it would panic.
- `return` at top level is **unwrapped**; `return` inside a function is unwrapped only when
  the call finishes. That is why `evalProgram` and `applyFunction` both unwrap, but
  `evalBlockStatement` does not.
- `Error` is a normal `Object`. It is not a Go error and it does not panic. The REPL prints
  `ERROR: ...` through `Inspect()`.
- Error messages are part of the tests. Changing a format string breaks behavior that users
  may rely on.

## Checkpoint

1. Why is `ReturnValue` needed if `return 10` could just evaluate to `10`?
2. `if (false) { 10 }` returns what, and why not an error?
3. Why does `true == true` work without a boolean branch in `evalInfixExpression`?
