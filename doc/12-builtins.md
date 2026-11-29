# 12 — Built-in functions and `len`

- **Commit:** `0d6be55 feat(evaluator): add builtin functions with len`
- **Book:** §4.3 (pp. 160–164)
- **Files:** `object/object.go`, `evaluator/builtins.go`, `evaluator/evaluator.go`
- **Depends on:** commit `95fea6e`.

## Goal

Let Monkey code call functions implemented in Go. The first one is `len`, which cannot be
written in Monkey itself because there is no string introspection primitive.

## A Go function as an object

```go
type BuiltinFunction func(args ...Object) Object

type Builtin struct {
	Fn BuiltinFunction
}

func (b *Builtin) Type() ObjectType { return BUILTIN_OBJ }
func (b *Builtin) Inspect() string  { return "builtin function" }
```

Wrapping the function in an `object.Object` means calls, arguments and returning values all
work through the existing machinery. The evaluator does not need a separate call path for
builtins — only one extra case in `applyFunction`.

## The builtin table

```go
var builtins = map[string]*object.Builtin{
	"len": &object.Builtin{
		Fn: func(args ...object.Object) object.Object {
			if len(args) != 1 {
				return newError("wrong number of arguments. got=%d, want=1",
					len(args))
			}

			switch arg := args[0].(type) {
			case *object.String:
				return &object.Integer{Value: int64(len(arg.Value))}
			default:
				return newError("argument to `len` not supported, got %s",
					args[0].Type())
			}
		},
	},
}
```

The table is a package-level map, not an environment entry. That keeps builtins out of the
scope chain and makes shadowing explicit: a `let len = ...` in user code wins because
identifier lookup checks the environment first.

## Lookup order

```go
func evalIdentifier(node *ast.Identifier, env *object.Environment) object.Object {
	if val, ok := env.Get(node.Value); ok {
		return val
	}

	if builtin, ok := builtins[node.Value]; ok {
		return builtin
	}

	return newError("identifier not found: " + node.Value)
}
```

Order matters: **environment, then builtins, then error**. Reversing it would make builtins
unshadowable.

## Calling a builtin

```go
func applyFunction(fn object.Object, args []object.Object) object.Object {
	switch fn := fn.(type) {
	case *object.Function:
		extendedEnv := extendFunctionEnv(fn, args)
		evaluated := Eval(fn.Body, extendedEnv)
		return unwrapReturnValue(evaluated)

	case *object.Builtin:
		return fn.Fn(args...)

	default:
		return newError("not a function: %s", fn.Type())
	}
}
```

Builtins do not get an environment and are not wrapped with `ReturnValue`, so
`unwrapReturnValue` is unnecessary here.

## Tests

```go
{`len("")`, 0},
{`len("four")`, 4},
{`len("hello world")`, 11},
{`len(1)`, "argument to `len` not supported, got INTEGER"},
{`len("one", "two")`, "wrong number of arguments. got=2, want=1"},
```

The test helper switches on the expected Go type: `int` → integer object, `string` → error
object with that message.

## Gotchas

- Argument count is checked inside every builtin. There is no shared arity helper yet; the
  duplication is deliberate at this size.
- Builtins receive exactly the evaluated arguments. They cannot see the environment, so
  anything scope-dependent must be a user function.
- `Inspect()` is `"builtin function"`. If a builtin ends up printed, that is what the user
  sees.
- Errors from builtins are `*object.Error`, not Go errors, and travel through the same
  propagation path.

## Checkpoint

1. Why is lookup order environment-then-builtins, not the reverse?
2. Why does `applyFunction` not call `unwrapReturnValue` for builtins?
3. What does `len` do with a multi-byte UTF-8 string, and why?
