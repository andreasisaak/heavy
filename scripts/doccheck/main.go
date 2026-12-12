// Command doccheck holds the repository's Markdown to its rules. Without arguments it checks
// every Markdown file git tracks or would track; with -hook it checks the file a Claude Code
// tool call wrote, as a PostToolUse hook.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	hook := flag.Bool("hook", false, "read a Claude Code hook's JSON from stdin and check the Markdown file it names")
	flag.Parse()
	root, err := Root(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "doccheck:", err)
		os.Exit(1)
	}
	if *hook {
		os.Exit(RunHook(root, os.Stdin, os.Stderr))
	}
	files := flag.Args()
	if len(files) == 0 {
		if files, err = Files(root); err != nil {
			fmt.Fprintln(os.Stderr, "doccheck:", err)
			os.Exit(1)
		}
	}
	problems := CheckFiles(root, files)
	for _, problem := range problems {
		fmt.Fprintln(os.Stderr, problem)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}
