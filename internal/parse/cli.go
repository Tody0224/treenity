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

func Treadmill(argv []string) (*Command, error) {

	var (
		i                int
		result           bool
		ipc_identifier   string
		request          string
		msg              string
		flag             string
		arguments        []string
		flag_n_arguments []string
		flags            []Flag
	)

	result, msg = ValidateCommand(argv[1:])

	if !result {

		return nil, errors.New(msg)
	}

	for !IsFlag(argv[i]) && i < len(argv) {
		i++
	}
	ipc_identifier = argv[0]
	request = argv[1]
	arguments = argv[2:i]
	flag_n_arguments = argv[i:]

	i = 0
	for i < len(flag_n_arguments) {
		flag = flag_n_arguments[i]
		if GetFlagInfo(flag) == 1 {
			flags = append(flags, CreateFlag(flag, ""))
		} else {
			i++
			flags = append(flags, CreateFlag(flag, flag_n_arguments[i]))
		}
		i++
	}

	return CreateCommand(ipc_identifier, request, arguments, flags), nil
}
