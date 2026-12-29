// Command ribotic-hello is an example of a ribotic plugin. A plugin is a program in any
// language: ribotic starts it with the arguments after its name.
package main

import (
	_ "embed"
	"fmt"
	"os"
)

// A plugin is one file, so it carries the licenses of what is in it.
//
//go:generate go run ../../cmd/ribotic-plugin licenses --out licenses.txt .
//go:embed licenses.txt
var licenses string

func main() {
	args := os.Args[1:]
	switch {
	case len(args) > 0 && args[0] == "say":
		name := "world"
		if len(args) > 1 {
			name = args[1]
		}
		fmt.Printf("hello %s\n", name)
	case len(args) == 1 && args[0] == "host":
		fmt.Printf("protocol %s, ribotic %s\n", os.Getenv("RIBOTIC_PROTOCOL"), os.Getenv("RIBOTIC_VERSION"))
	case len(args) == 1 && args[0] == "licenses":
		fmt.Print(licenses)
	default:
		fmt.Fprintln(os.Stderr, "usage: ribotic hello say [NAME] | host | licenses")
		os.Exit(2)
	}
}
