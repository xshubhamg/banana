# 09 — Bindings, functions and closures

- **Commit:** `644cd29 feat(evaluator): evaluate bindings, functions and closures`
- **Book:** §3.9–3.11 (pp. 136–151)
- **Files:** `object/object.go`, `evaluator/evaluator.go`, `evaluator/evaluator_test.go`
- **Depends on:** commit `499deb1`.

## Goal

Make names and functions work: `let` binds, identifiers resolve through the environment,
function literals capture their definition environment, and calls evaluate the body in a fresh
scope. The last test — a function returning a function — is the one that proves closures.

## `let` binds, and returns nothing

```go
case *ast.LetStatement:
	val := Eval(node.Value, env)
	if isError(val) {
		return val
	}
	env.Set(node.Name.Value, val)
```

There is no `return` in this case, so it evaluates to `nil`. That is intentional: a `let`
statement should not print a value in the REPL. `env.Set` still returns the value, but the
evaluator ignores it.

## Identifier lookup

```go
func evalIdentifier(node *ast.Identifier, env *object.Environment) object.Object {
	val, ok := env.Get(node.Value)
	if !ok {
		return newError("identifier not found: " + node.Value)
	}
	return val
}
```

`Get` already walks the scope chain, so identifiers work inside blocks and functions without
any extra code here.

## Functions capture their environment

```go
type Function struct {
	Parameters []*ast.Identifier
	Body       *ast.BlockStatement
	Env        *Environment
}
```

The `Env` field is the environment that was active **when the function literal was
evaluated**, not when it is called. Storing it is the entire closure mechanism:

```go
case *ast.FunctionLiteral:
	params := node.Parameters
	body := node.Body
	return &object.Function{Parameters: params, Env: env, Body: body}
```

## Calls

```go
case *ast.CallExpression:
	function := Eval(node.Function, env)
	if isError(function) {
		return function
	}

	args := evalExpressions(node.Arguments, env)
	if len(args) == 1 && isError(args[0]) {
		return args[0]
	}

	return applyFunction(function, args)
```

The function position is evaluated like any expression, so `fn(x) { x }(5)` and
`add(5, 10)` take the same path. Arguments are evaluated left to right before the call:

```go
func evalExpressions(exps []ast.Expression, env *object.Environment) []object.Object {
	var result []object.Object

	for _, e := range exps {
		evaluated := Eval(e, env)
		if isError(evaluated) {
			return []object.Object{evaluated}
		}
		result = append(result, evaluated)
	}

	return result
}
```

The `len(args) == 1 && isError(args[0])` check is the error short-circuit: `evalExpressions`
returns a one-element slice containing the error.

## Applying a function

```go
func applyFunction(fn object.Object, args []object.Object) object.Object {
	function, ok := fn.(*object.Function)
	if !ok {
		return newError("not a function: %s", fn.Type())
	}

	extendedEnv := extendFunctionEnv(function, args)
	evaluated := Eval(function.Body, extendedEnv)
	return unwrapReturnValue(evaluated)
}

func extendFunctionEnv(fn *object.Function, args []object.Object) *object.Environment {
	env := object.NewEnclosedEnvironment(fn.Env)

	for paramIdx, param := range fn.Parameters {
		env.Set(param.Value, args[paramIdx])
	}

	return env
}

func unwrapReturnValue(obj object.Object) object.Object {
	if returnValue, ok := obj.(*object.ReturnValue); ok {
		return returnValue.Value
	}
	return obj
}
```

Why a new environment instead of binding parameters in the caller's scope? Consider:

```js
let i = 5;
let printNum = fn(i) { i; };
printNum(10);
i;          // must still be 5
```

Writing parameters into the current environment would overwrite `i`. Extending instead keeps
the caller's bindings intact. And the new environment is enclosed by `fn.Env`, not by the
caller's environment — so a function sees the scope where it was **defined**.

## Closures

```js
let newAdder = fn(x) {
  fn(y) { x + y };
};
let addTwo = newAdder(2);
addTwo(3);
```

Step by step:

1. `newAdder` is a `Function` whose `Env` is the global environment.
2. `newAdder(2)` creates an enclosed environment `{x: 2}` and evaluates the inner
   `fn(y) { x + y }` there.
3. That inner function stores `Env = {x: 2}`.
4. `addTwo(3)` extends `{x: 2}` with `{y: 3}` and evaluates `x + y` → `5`.

The `{x: 2}` environment stays alive because the returned function holds a pointer to it.
That is the whole trick.

## Tests

- `TestLetStatements` — chained bindings: `let a = 5; let b = a; let c = a + b + 5; c;`
- `TestFunctionObject` — parameters and body survive as AST nodes.
- `TestFunctionApplication` — implicit return, explicit `return`, multiple parameters,
  arguments evaluated before the call, immediately-invoked literal.
- `TestClosures` — `newAdder` above.
- `TestReturnStatements` gains function cases to prove `return` unwraps at the call boundary,
  not at the block boundary.
- `TestErrorHandling` gains `"foobar"` → `identifier not found: foobar`.

## Gotchas

- **Arity is not checked.** `fn(x) { x }()` indexes `args[0]` and panics. The book leaves
  this for a later extension; know that it is a deliberate gap.
- `unwrapReturnValue` belongs in `applyFunction`, not in `evalBlockStatement`. Unwrapping in
  the block would let a `return` inside a nested function escape the wrong function.
- `Function.Env` is a pointer. If environments were copied, closures would see stale scopes.
- `let` inside a function binds in the function's enclosed environment and disappears when
  the call returns.
- A function object is a value: it can be returned, stored in a variable, and passed as an
  argument. Calls are just infix `(` in the AST.

## Checkpoint

1. Why must parameter bindings go into a new environment instead of the caller's?
2. Which environment does a function literal capture — caller's or definer's?
3. Where is `ReturnValue` unwrapped, and what breaks if you unwrap it in `evalBlockStatement`?
