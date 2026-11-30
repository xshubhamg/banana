package repl

import (
	"bytes"
	"os"
	"path/filepath"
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

func TestRunFileEvaluatesWholeProgram(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program.banana")
	code := "let add = fn(x, y) {\n  x + y;\n};\nadd(2, 3);\n"

	if err := os.WriteFile(path, []byte(code), 0o644); err != nil {
		t.Fatalf("could not write test file: %s", err)
	}

	out := &bytes.Buffer{}
	if err := RunFile(path, out); err != nil {
		t.Fatalf("RunFile returned an error: %s", err)
	}

	if out.String() != "5\n" {
		t.Errorf("wrong output. got=%q", out.String())
	}
}

func TestRunFileCapturesPuts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program.banana")
	if err := os.WriteFile(path, []byte(`puts("hi");`), 0o644); err != nil {
		t.Fatalf("could not write test file: %s", err)
	}

	out := &bytes.Buffer{}
	if err := RunFile(path, out); err != nil {
		t.Fatalf("RunFile returned an error: %s", err)
	}

	if out.String() != "hi\n" {
		t.Errorf("wrong output. got=%q", out.String())
	}
}

func TestRunFileReturnsErrorOnMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.banana")

	if err := RunFile(path, &bytes.Buffer{}); err == nil {
		t.Error("expected an error for a missing file")
	}
}

func TestRunFileReturnsErrorOnBadProgram(t *testing.T) {
	for _, code := range []string{"let = 5;", "5 + true;"} {
		path := filepath.Join(t.TempDir(), "program.banana")
		if err := os.WriteFile(path, []byte(code), 0o644); err != nil {
			t.Fatalf("could not write test file: %s", err)
		}

		if err := RunFile(path, &bytes.Buffer{}); err == nil {
			t.Errorf("%q: expected an error", code)
		}
	}
}

func TestStartHandlesLongLine(t *testing.T) {
	long := strings.Repeat("x", 70000)
	in := strings.NewReader(`"` + long + `";` + "\n42;\n")
	out := &bytes.Buffer{}

	Start(in, out)

	want := ">> " + long + "\n>> 42\n>> "
	if out.String() != want {
		t.Errorf("long line was not evaluated. got %d bytes, want %d",
			len(out.String()), len(want))
	}
}
