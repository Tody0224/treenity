package parse

import (
	"errors"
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

	var i int

	i = 0
	for i < len(args) && !IsFlag(args[i]) {
		i++
	}
	return args[:i]
}

func GetFlags(args []string) []Flag {

	var i int
	var flag string
	var flags []Flag

	i = 0
	for i < len(args) && !IsFlag(args[i]) {
		i++
	}

	for i < len(args) {
		flag = args[i]
		if args[i] == "--raw" {
			flags = append(flags, CreateFlag(flag, ""))
		} else {
			i++
			flags = append(flags, CreateFlag(flag, args[i]))
		}
		i++
	}

	return flags
}

func Treadmill(argv []string) (*Command, error) {

	var (
		result         bool
		msg            string
		ipc_identifier string
		request        string
		arguments      []string
		flags          []Flag
	)

	result, msg = ValidateCommand(argv[1:])

	if !result {

		return nil, errors.New(msg)
	}

	ipc_identifier = argv[0]
	request = argv[1]
	arguments = GetArguments(argv[2:])
	flags = GetFlags(argv)

	return CreateCommand(ipc_identifier, request, arguments, flags), nil
}
