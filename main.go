package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("ptree", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	name := flags.String("name", "", "case-insensitive process name filter")
	depth := flags.Int("depth", 3, "maximum descendant depth")
	root := flags.Int("root", 1, "root process id")
	procRoot := flags.String("proc", "/proc", "proc filesystem mount")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *depth < 0 {
		fmt.Fprintln(os.Stderr, "ptree: depth must be non-negative")
		return 2
	}
	if *root <= 0 {
		fmt.Fprintln(os.Stderr, "ptree: root must be positive")
		return 2
	}

	processes, err := ReadProcesses(*procRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ptree: %v\n", err)
		return 1
	}
	tree, err := BuildTree(processes, *root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ptree: %v\n", err)
		return 1
	}
	for _, line := range RenderLines(tree, *name, *depth) {
		fmt.Println(line)
	}
	return 0
}
