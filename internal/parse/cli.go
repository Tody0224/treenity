package parse

import (
	"errors"
	"fmt"
)

type Command struct {
	Ipc_identifier string
	Request        string
	Arguments      []string
	Flags          []Flag
}

type Flag struct {
	Request  string
	Argument string
}

func CreateFlag(request string, argument string) Flag {
	return Flag{
		Request:  request,
		Argument: argument,
	}
}

func CreateCommand(ipc_identifier string, request string, arguments []string, flags []Flag) *Command {
	return &Command{
		Ipc_identifier: ipc_identifier,
		Request:        request,
		Arguments:      arguments,
		Flags:          flags,
	}
}

func GetArguments(args []string) []string {
	i := 0
	for i < len(args) && !IsFlag(args[i]) {
		i++
	}
	return args[:i]
}

func GetFlags(args []string) ([]Flag, error) {
	i := 0
	for i < len(args) && !IsFlag(args[i]) {
		i++
	}

	var flags []Flag
	for i < len(args) {
		flag := args[i]
		if flag == "--raw" {
			flags = append(flags, CreateFlag(flag, ""))
			i++
			continue
		}
		if i+1 >= len(args) {
			return nil, fmt.Errorf("missing argument for %q flag", flag)
		}
		i++
		flags = append(flags, CreateFlag(flag, args[i]))
		i++
	}

	return flags, nil
}

func Treadmill(argv []string) (*Command, error) {
	if len(argv) < 2 {
		return nil, errors.New("No Command Given\nExample: ./client <ipc identifier> <command> <command arguments> <flag> <flag arguments>")
	}

	ok, msg := ValidateCommand(argv[1:])
	if !ok {
		return nil, errors.New(msg)
	}

	ipc_identifier := argv[0]
	request := argv[1]
	rest := argv[2:]
	arguments := GetArguments(rest)

	var flagSlice []string
	if len(arguments) < len(rest) {
		flagSlice = rest[len(arguments):]
	}

	flags, err := GetFlags(flagSlice)
	if err != nil {
		return nil, err
	}

	return CreateCommand(ipc_identifier, request, arguments, flags), nil
}
