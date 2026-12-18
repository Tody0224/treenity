package parse

import (
	"fmt"
)

func ValidateCommand(args []string) (bool, string) {

	var request string
	var arguments []string
	var valid_requests map[string]int

	if len(args) < 2 {
		return false, "Wrong Usage!\nExample: ./client <ipc identifier> <command> <commang arguments> <flag> <flag arguments>\n"
	}

	valid_requests = map[string]int{

		"create":    1,
		"list":      0,
		"produce":   1,
		"subscribe": 2,
		"info":      1,
	}
	request = args[0]
	arguments = args[1:]

	_, ok := valid_requests[request]
	if !ok {
		return false, "Invalid request!!!!!"
	}

	if len(arguments) != valid_requests[request] {
		return false, fmt.Sprintf("%q resquest only takes %d arguments!!!", request, valid_requests[request])
	}

	return true, ""
}
