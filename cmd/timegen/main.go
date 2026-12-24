// Command timegen compiles a Mycroft time control file.
package main

import (
	"fmt"
	"os"
	"sherlock/internal/timing"
)

func run(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: timegen def_file time_file")
	}
	source, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	data, err := timing.Compile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(args[1], data, 0644)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
