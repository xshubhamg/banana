# 14 — Hashes and hashable keys

- **Commit:** `9ee16c2 feat: add hash literals and hash index expressions`
- **Book:** §4.5 (pp. 181–197)
- **Files:** `token/token.go`, `lexer/lexer.go`, `ast/ast.go`, `parser/parser.go`, `object/object.go`, `object/object_test.go`, `evaluator/evaluator.go`
- **Depends on:** commits `95fea6e`, `8686c4a`.

## Goal

Add map literals `{"name": "Alice", 99: "integer key", true: "boolean key"}` and lookup by
index expression `hash[key]`, with string, integer and boolean keys.

## The naive implementation fails

The obvious design is:

```go
type Hash struct {
	Pairs map[Object]Object
}
```

It does not work. Go compares map keys by identity for pointer types. `&String{"name"}` used
to insert and a freshly allocated `&String{"name"}` used to look up are different pointers:

```go
name1 := &object.String{Value: "name"}
name2 := &object.String{Value: "name"}
// name1 == name2              -> false
// map[name1] with name2       -> miss
```

Iterating every key to compare values would turn O(1) lookup into O(n). The fix is to derive
a **comparable value key** from any hashable object.

## `HashKey`

```go
type HashKey struct {
	Type  ObjectType
	Value uint64
}
```

`Type` scopes keys by object type, so a string and an integer that happen to hash to the same
number can never collide. `HashKey` contains only comparable fields, so it works as a Go map
key.

```go
func (b *Boolean) HashKey() HashKey {
	var value uint64
	if b.Value {
		value = 1
	} else {
		value = 0
	}
	return HashKey{Type: b.Type(), Value: value}
}

func (i *Integer) HashKey() HashKey {
	return HashKey{Type: i.Type(), Value: uint64(i.Value)}
}

func (s *String) HashKey() HashKey {
	h := fnv.New64a()
	h.Write([]byte(s.Value))
	return HashKey{Type: s.Type(), Value: h.Sum64()}
}
```

`fnv` gives a stable 64-bit hash of the string contents. Two strings with the same text
produce the same `HashKey`, which is exactly the property a map needs.

## Hashable, HashPair, Hash

```go
type Hashable interface {
	HashKey() HashKey
}

type HashPair struct {
	Key   Object
	Value Object
}

type Hash struct {
	Pairs map[HashKey]HashPair
}
```

Keeping the original `Key` object in `HashPair` is not needed for lookup, but it is needed to
print the hash (`Inspect`) and would be needed for iteration. Store it while it is available.

## AST and parser

```go
type HashLiteral struct {
	Token token.Token
	Pairs map[Expression]Expression
}
```

Keys and values are both arbitrary expressions at parse time. Type checking is deferred to
evaluation because `let key = "name"; {key: 1}` is valid — the key expression is an
identifier, not a string literal.

```go
p.registerPrefix(token.LBRACE, p.parseHashLiteral)
```

```go
func (p *Parser) parseHashLiteral() ast.Expression {
	hash := &ast.HashLiteral{Token: p.curToken}
	hash.Pairs = make(map[ast.Expression]ast.Expression)

	for !p.peekTokenIs(token.RBRACE) {
		p.nextToken()
		key := p.parseExpression(LOWEST)

		if !p.expectPeek(token.COLON) {
			return nil
		}

		p.nextToken()
		value := p.parseExpression(LOWEST)
		hash.Pairs[key] = value

		if !p.peekTokenIs(token.RBRACE) && !p.expectPeek(token.COMMA) {
			return nil
		}
	}

	if !p.expectPeek(token.RBRACE) {
		return nil
	}

	return hash
}
```

`{` was previously only a block delimiter, consumed by `expectPeek` in `if`/`fn`. Registering
it as a prefix function does not conflict: block parsing never goes through `parseExpression`.

## Evaluation

```go
func evalHashLiteral(node *ast.HashLiteral, env *object.Environment) object.Object {
	pairs := make(map[object.HashKey]object.HashPair)

	for keyNode, valueNode := range node.Pairs {
		key := Eval(keyNode, env)
		if isError(key) {
			return key
		}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return newError("unusable as hash key: %s", key.Type())
		}

		value := Eval(valueNode, env)
		if isError(value) {
			return value
		}

		pairs[hashKey.HashKey()] = object.HashPair{Key: key, Value: value}
	}

	return &object.Hash{Pairs: pairs}
}
```

Lookup adds a case to the existing index dispatcher:

```go
case left.Type() == object.HASH_OBJ:
	return evalHashIndexExpression(left, index)
```

```go
func evalHashIndexExpression(hash, index object.Object) object.Object {
	hashObject := hash.(*object.Hash)

	key, ok := index.(object.Hashable)
	if !ok {
		return newError("unusable as hash key: %s", index.Type())
	}

	pair, ok := hashObject.Pairs[key.HashKey()]
	if !ok {
		return NULL
	}

	return pair.Value
}
```

A missing key returns `null`, matching array out-of-bounds behavior.

## Tests

- `object`: same-content keys produce equal `HashKey`s; different content/type does not.
- Parser: string keys, empty hash, expression values; integer and boolean keys also parse.
- Evaluator: a hash mixing string, identifier, concatenated-string, integer and boolean
  keys; lookups by string/int/bool; missing keys → `null`; function key →
  `unusable as hash key: FUNCTION`.

## Gotchas

- Only objects implementing `Hashable` can be keys. Arrays, hashes, functions and builtins
  are rejected at evaluation time.
- `Hash.Inspect()` iterates a Go map, so printed pair order is not stable. Do not assert on
  it in tests.
- `ast.HashLiteral.String()` has the same ordering caveat.
- The parser stores pairs in `map[Expression]Expression`; two syntactically identical key
  expressions collapse into one. That matches source semantics closely enough for Monkey.
- String hashing is content-based while booleans use identity singletons; both converge to
  the same `HashKey` shape.

## Checkpoint

1. Why does `map[Object]Object` fail for lookups with an equal string?
2. What does the `Type` field in `HashKey` prevent?
3. Why can the parser not reject `{[1]: 2}` at parse time?
