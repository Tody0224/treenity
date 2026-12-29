package main

import (
	"fmt"
	"os"
	"parse"
)

func main() {

	var args []string
	var command *parse.Command
	args = os.Args[1:]

	command = parse.CreateCommand(args)

	fmt.Print(command.Ipc_identifier)
	fmt.Print(command.Request)
	fmt.Print(command.Arguments)

}
