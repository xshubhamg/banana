# Banana

A small interpreter for the Banana programming language, written in Go.

## Status

Chapters 1–4 of *Writing an Interpreter in Go* are complete. The interpreter supports
`let`, `return`, identifiers, integers, booleans, strings, arrays, hashes, prefix/infix
expressions, `if`/`else`, errors, functions, calls and closures, plus the builtins
`len`, `first`, `last`, `rest`, `push` and `puts`.

## Run

```sh
go run .
```

Then type at the `>> ` prompt:

```
>> let add = fn(x, y) { x + y; };
>> add(5, 10);
15
>> "Hello" + " " + "World!";
Hello World!
>> let a = [1, 2, 3];
>> push(a, 4);
[1, 2, 3, 4]
>> let person = {"name": "Alice", "age": 24};
>> person["name"];
Alice
>> len("banana");
6
>> puts("Hello", "world");
Hello
world
null
>> 5 + true;
ERROR: type mismatch: INTEGER + BOOLEAN
```

## Scripts

You can run a file as one program (multi-line functions work):

```sh
go run . examples/fib.banana
```

See [examples/README.md](examples/README.md) for the six example programs.

## Syntax

```js
let five = 5;
let ten = 10;

let add = fn(x, y) {
  x + y;
};

let result = add(five, ten);

if (result > 10) {
  return true;
} else {
  return false;
}
```

Supported tokens: integers, strings, identifiers, `let`, `fn`, `if`, `else`, `return`,
`true`, `false`, `+ - * / !`, `= == != < >`, and `, ; : ( ) [ ] { }`.

## Tests

```sh
go test ./...
```

## Notes

`doc/` has one note per chapter-2 and chapter-3 commit, in order — goal, code walkthrough
with snippets, tests, gotchas and checkpoint questions. Start at
[doc/README.md](doc/README.md).
