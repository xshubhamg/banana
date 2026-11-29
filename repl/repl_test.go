package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestStartEvaluatesExpressions(t *testing.T) {
	in := strings.NewReader("5;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	want := ">> 5\n>> "
	if out.String() != want {
		t.Errorf("wrong output. want=%q, got=%q", want, out.String())
	}
}

func TestStartKeepsBindingsAcrossLines(t *testing.T) {
	in := strings.NewReader("let x = 5;\nx + 5;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	want := ">> >> 10\n>> "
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

func TestStartPrintsRuntimeErrors(t *testing.T) {
	in := strings.NewReader("5 + true;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	want := "ERROR: type mismatch: INTEGER + BOOLEAN"
	if !strings.Contains(out.String(), want) {
		t.Errorf("expected %q, got=%q", want, out.String())
	}
}
