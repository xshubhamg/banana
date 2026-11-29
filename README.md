# Banana

A small interpreter for the Banana programming language, written in Go.

## Status

Chapter 2 of *Writing an Interpreter in Go* is complete. The lexer and the Pratt parser
handle `let`, `return`, identifiers, integers, booleans, prefix/infix expressions,
`if`/`else`, function literals and calls. The REPL parses a line and prints the AST;
evaluation is next (chapter 3).

## Run

```sh
go run .
```

Then type at the `>> ` prompt:

```
>> let add = fn(x, y) { x + y; };
let add = fn(x, y) (x + y);
>> add(5, 10);
add(5, 10)
>> 1 + 2 * 3;
(1 + (2 * 3))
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

`doc/` has one note per chapter-2 commit, in order — goal, code walkthrough with snippets,
tests, gotchas and checkpoint questions. Start at [doc/README.md](doc/README.md).
