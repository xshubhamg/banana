# Banana

A small interpreter for the Banana programming language, written in Go.

## Status

Early work in progress. The lexer is done. The REPL currently prints tokens; parsing and evaluation are not implemented yet.

## Run

```sh
go run .
```

Then type at the `>> ` prompt:

```
>> let add = fn(x, y) { x + y; };
{Type:LET Literal:let}
{Type:IDENT Literal:add}
...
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
