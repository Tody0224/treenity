package parse

import (
	"errors"
)

type Command struct {
	Ipc_identifier string
	Request        string
	Arguments      []string
}

/*type flag struct {

	request string
	arguments []string

}*/

func CreateCommand(ipc_identifier string, request string, arguments []string) *Command {

	return &Command{

		Ipc_identifier: ipc_identifier,
		Request:        request,
		Arguments:      arguments,
	}

}

func Treadmill(argv []string) (*Command, error) {

	var (
		ipc_identifier string
		request        string
		arguments      []string
		result         bool
		msg            string
	)

	result, msg = ValidateCommand(argv[1:])

	if !result {

		return nil, errors.New(msg)
	}

	ipc_identifier = argv[0]
	request = argv[1]
	arguments = argv[2:]

	return CreateCommand(ipc_identifier, request, arguments), nil
}
