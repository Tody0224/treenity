package main

import (
	"fmt"
	"os"
	"treenity/internal/parse"
)

func main() {

	var args []string
	var command *parse.Command
	args = os.Args[1:]

	command, err := parse.Treadmill(args)

	if err != nil {
		fmt.Print(err)
		os.Exit(1)
	}
	fmt.Printf("Ipc Identifier: %s\nRequest: %s\nArguments: %q\n\n", &command.Ipc_identifier, &command.Request, &command.Arguments)
	for i, flag := range command.Flags {
		fmt.Printf("Flag %d: %q\nArgument: %q\n\n", (i + 1), &flag.Request, &flag.Argument)
	}

}
