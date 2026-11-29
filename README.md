# Banana

A small interpreter for the Banana programming language, written in Go.

## Status

Chapters 1–3 of *Writing an Interpreter in Go* are complete. The lexer, Pratt parser and
tree-walking evaluator handle `let`, `return`, identifiers, integers, booleans,
prefix/infix expressions, `if`/`else`, errors, function literals, calls and closures.
The REPL evaluates a line and prints the value.

## Run

```sh
go run .
```

Then type at the `>> ` prompt:

```
>> let add = fn(x, y) { x + y; };
>> add(5, 10);
15
>> 1 + 2 * 3;
7
>> let newAdder = fn(x) { fn(y) { x + y; }; };
>> let addTwo = newAdder(2);
>> addTwo(3);
5
>> 5 + true;
ERROR: type mismatch: INTEGER + BOOLEAN
```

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

Supported tokens: integers, identifiers, `let`, `fn`, `if`, `else`, `return`, `true`, `false`, `+ - * / !`, `= == != < >`, and `, ; ( ) { }`.

## Tests

```sh
go test ./...
```

## Notes

`doc/` has one note per chapter-2 and chapter-3 commit, in order — goal, code walkthrough
with snippets, tests, gotchas and checkpoint questions. Start at
[doc/README.md](doc/README.md).
