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
		fmt.Print("faz o L")
		os.Exit(1)
	}
	fmt.Println(command.Ipc_identifier)
	fmt.Println(command.Request)
	fmt.Println(command.Arguments)

}
