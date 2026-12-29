// Command ribotic-hello is an example of a ribotic plugin. A plugin is a program in any
// language: ribotic starts it with the arguments after its name.
package main

import (
	"fmt"
	"os"
)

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
	default:
		fmt.Fprintln(os.Stderr, "usage: ribotic hello say [NAME] | host")
		os.Exit(2)
	}
}
