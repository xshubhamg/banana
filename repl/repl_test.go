package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestStartParsesAndPrintsAST(t *testing.T) {
	in := strings.NewReader("let x = 5;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	want := ">> let x = 5;\n>> "
	if out.String() != want {
		t.Errorf("wrong output. want=%q, got=%q", want, out.String())
	}
}

func TestStartPrintsParserErrors(t *testing.T) {
	in := strings.NewReader("let = 5;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	if !strings.Contains(out.String(), "parser errors") {
		t.Errorf("expected parser errors, got=%q", out.String())
	}
}
