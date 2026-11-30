package repl

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"banana/evaluator"
	"banana/lexer"
	"banana/object"
	"banana/parser"
)

const PROMPT = ">> "

// Start reads lines, parses and evaluates them, and prints the resulting value.
// One environment is shared across lines, so bindings survive.
func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	env := object.NewEnvironment()

	for {
		fmt.Fprint(out, PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(out, "input error: %s\n", err)
			}
			return
		}

		_ = run(scanner.Text(), env, out, false)
	}
}

func printParserErrors(out io.Writer, errors []string) {
	io.WriteString(out, "Woops! We ran into some banana business here!\n")
	io.WriteString(out, " parser errors:\n")
	for _, msg := range errors {
		io.WriteString(out, "\t"+msg+"\n")
	}
}

// RunFile evaluates a whole .banana file in one program. Unlike the REPL it
// does not print a null final value, which keeps scripts that end in puts quiet.
// The error is already printed to out; the caller decides the exit status.
func RunFile(path string, out io.Writer) error {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(out, "could not read %s: %s\n", path, err)
		return err
	}

	return run(string(data), object.NewEnvironment(), out, true)
}

// run lexes, parses and evaluates one program. skipNull keeps scripts that end
// in a null value quiet.
func run(input string, env *object.Environment, out io.Writer, skipNull bool) error {
	evaluator.Out = out

	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		printParserErrors(out, p.Errors())
		return fmt.Errorf("parser errors")
	}

	evaluated := evaluator.Eval(program, env)
	if evaluated == nil {
		return nil
	}
	if skipNull && evaluated.Type() == object.NULL_OBJ {
		return nil
	}

	io.WriteString(out, evaluated.Inspect())
	io.WriteString(out, "\n")

	if evaluated.Type() == object.ERROR_OBJ {
		return fmt.Errorf("%s", evaluated.Inspect())
	}

	return nil
}
