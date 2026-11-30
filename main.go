package main

import (
	"fmt"
	"os"
	"os/user"

	"banana/repl"
)

func main() {
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: banana [script.banana]")
		os.Exit(2)
	}

	if len(os.Args) == 2 {
		if err := repl.RunFile(os.Args[1], os.Stdout); err != nil {
			os.Exit(1)
		}
		return
	}

	username := "friend"
	if current, err := user.Current(); err == nil {
		username = current.Username
	}

	fmt.Printf("Hello %s, This is the Banana Programming Language!\n", username)
	fmt.Printf("Feel free to type in commands\n")
	repl.Start(os.Stdin, os.Stdout)
}
