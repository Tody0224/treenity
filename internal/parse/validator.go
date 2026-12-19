package parse

import (
	"fmt"
	"slices"
	"strings"
)

func ValidateCommand(args []string) (bool, string) {

	var i int
	var j int
	var request string
	var arguments []string
	var valid_requests map[string]int
	var flag_n_arguments []string
	var valid_flags map[string]int
	var flag string
	var flags_detected []string

	valid_requests = map[string]int{

		"create":    1,
		"list":      0,
		"produce":   1,
		"subscribe": 2,
		"info":      1,
	}

	valid_flags = map[string]int{

		"--raw":    0,
		"--prefix": 1,
		"--offset": 1,
	}

	if len(args) == 0 {
		return false, "No Command Given\nExample: ./client <ipc identifier> <command> <command arguments> <flag> <flag arguments>\n"
	}

	request = args[0]

	_, ok := valid_requests[request]
	if !ok {
		return false, "Invalid request!!!!!"
	}

	for _, arg := range args[1:] {

		if strings.HasPrefix(arg, "--") {
			break
		} else {
			arguments = append(arguments, arg)
		}
	}

	if len(arguments) != valid_requests[request] {
		return false, fmt.Sprintf("%q resquest only takes %d arguments!!!", request, valid_requests[request])
	}

	flag_n_arguments = args[(1 + len(arguments)):]

	if len(flag_n_arguments) > 0 {

		if request == "produce" || request == "subscribe" {

			i = 0
			for i < len(flag_n_arguments) {

				j = i + 1
				flag = flag_n_arguments[i]
				if strings.HasPrefix(flag, "--") {

					_, ok := valid_flags[flag]
					if !ok {
						return false, "Invalid flag!!!!!"
					}
					if j < len(flag_n_arguments) {
						if !strings.HasPrefix(flag_n_arguments[j], "--") {
							if flag == "--raw" {
								return false, "'--raw' takes no arguments!!!"
							}
						} else {
							if flag != "--raw" {
								return false, fmt.Sprintf("Missing arguments for %q flag", flag)
							}
						}
					} else {
						if flag != "--raw" {
							return false, fmt.Sprintf("Missing arguments for %q flag", flag)
						}
					}
					if slices.Contains(flags_detected, flag) {
						return false, fmt.Sprintf("Duplicated %q flag", flag)
					}
					flags_detected = append(flags_detected, flag)
					i++
				} else {
					if j < len(flag_n_arguments) {
						if !strings.HasPrefix(flag_n_arguments[j], "--") {
							return false, "Too many arguments for flag!!"
						}
					}
					i++
				}
			}

		} else {
			return false, fmt.Sprintf("%q resquest takes no flags!!!", request)
		}
	}

	return true, ""
}
