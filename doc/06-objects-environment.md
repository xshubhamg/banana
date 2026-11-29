# 06 — Object system and environment

- **Commit:** `45dbe8e feat(object): add value system and environment`
- **Book:** §3.1–3.4 (pp. 103–110)
- **Files:** `object/object.go`, `object/environment.go`
- **Depends on:** the AST (`0c26b3f`).

## Goal

The parser produces `ast.Node`s. Evaluation has to produce **values that live at runtime**
and survive between statements: the `5` bound to `a`, the result of `a + a`, `true`, and the
absence of a value. The `object` package defines that runtime representation.

## One interface, many structs

```go
type ObjectType string

type Object interface {
	Type() ObjectType
	Inspect() string
}
```

`ObjectType` is a string, exactly like `token.TokenType`, so errors can print it. `Type()`
is used for dispatch and error messages; `Inspect()` is the user-facing representation.

The book calls this an "object system" even though Monkey is not object-oriented. A better
name is value representation: every runtime value is a struct behind a common interface.

```go
type Integer struct{ Value int64 }

func (i *Integer) Type() ObjectType { return INTEGER_OBJ }
func (i *Integer) Inspect() string  { return fmt.Sprintf("%d", i.Value) }

type Boolean struct{ Value bool }

func (b *Boolean) Type() ObjectType { return BOOLEAN_OBJ }
func (b *Boolean) Inspect() string  { return fmt.Sprintf("%t", b.Value) }

type Null struct{}

func (n *Null) Type() ObjectType { return NULL_OBJ }
func (n *Null) Inspect() string  { return "null" }
```

Why not use Go's `int64` and `bool` directly? Because `Eval` must return one type, and
operators have to distinguish `true` from `5` without type assertions at every step. Wrapping
also gives every value a uniform `Inspect()` for the REPL.

`Null` is a struct with no fields: there is only one absence of a value. The evaluator will
keep a single `NULL` instance for the same reason it keeps one `TRUE` and one `FALSE` (next
commit).

## Environment: names to values

```go
type Environment struct {
	store map[string]Object
	outer *Environment
}

func NewEnvironment() *Environment {
	s := make(map[string]Object)
	return &Environment{store: s, outer: nil}
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}

func (e *Environment) Get(name string) (Object, bool) {
	obj, ok := e.store[name]
	if !ok && e.outer != nil {
		obj, ok = e.outer.Get(name)
	}
	return obj, ok
}

func (e *Environment) Set(name string, val Object) Object {
	e.store[name] = val
	return val
}
```

This is a linked scope chain, not a flat symbol table. Lookup walks outward; assignment always
writes to the current scope. That single design decision is what makes closures work later:
a function keeps a pointer to the environment where it was defined, and calls create a fresh
enclosed environment for parameters.

`outer` is unexported, so only `object` can construct the chain. That prevents callers from
building a malformed environment.

## Why `Set` returns the value

`Set` returning `Object` is a small convenience: `env.Set(name, val)` can be used in an
expression context if needed. Evaluation of `let` deliberately ignores the return value
(see note 09), because a `let` should not print anything in the REPL.

## Tests

No tests in this commit — the book introduces them with `Eval`. The package is exercised
indirectly by every evaluator test from the next commit onward.

## Gotchas

- `Object` methods use pointer receivers (`*Integer`, `*Boolean`). `NULL` and `TRUE`/`FALSE`
  are shared pointers; comparing them with `==` compares identity, which is exactly what the
  evaluator wants for booleans later.
- `Null` has no fields, but `&object.Null{}` is still a pointer. Two separately allocated
  nulls would not be `==`; the evaluator avoids that by using one singleton.
- Environment lookup returns `(Object, bool)`. Do not return a nil object and hope the caller
  checks — the bool is the contract.
- The cycle `object → ast` is safe because `ast` does not import `object`.

## Checkpoint

1. Why does `Eval` return `object.Object` instead of a Go `interface{}`?
2. What does `outer` buy us that a single `map[string]Object` cannot?
3. Why is `Null` a pointer type if it carries no data?
