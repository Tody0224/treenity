package parse

import (
	"fmt"
	"slices"
)

func ValidateCommand(args []string) (bool, string) {

	var i int
	var j int
	var request string
	var arguments []string
	var flag_n_arguments []string
	var flag string
	var flags_detected []string

	if len(args) == 0 {
		return false, "No Command Given\nExample: ./client <ipc identifier> <command> <command arguments> <flag> <flag arguments>\n"
	}

	request = args[0]

	ok, arg_count := GetRequestInfo(request)
	if !ok {
		return false, "Invalid request!!!!!"
	}

	for _, arg := range args[1:] {

		if IsFlag(arg) {
			break
		} else {
			arguments = append(arguments, arg)
		}
	}

	if len(arguments) != arg_count {
		return false, fmt.Sprintf("%q resquest only takes %d arguments!!!", request, arg_count)
	}

	flag_n_arguments = args[(1 + len(arguments)):]

	if len(flag_n_arguments) > 0 {

		if request == "produce" || request == "subscribe" {

			i = 0
			for i < len(flag_n_arguments) {

				j = i + 1
				flag = flag_n_arguments[i]
				if IsFlag(flag) {

					if GetFlagInfo(flag) == 0 {
						return false, "Invalid flag!!!!!"
					}
					if j < len(flag_n_arguments) {
						if !IsFlag(flag_n_arguments[j]) {
							if GetFlagInfo(flag) == 1 {
								return false, "'--raw' takes no arguments!!!"
							}
						} else {
							if GetFlagInfo(flag) == 2 {
								return false, fmt.Sprintf("Missing arguments for %q flag", flag)
							}
						}
					} else {
						if GetFlagInfo(flag) == 2 {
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
						if !IsFlag(flag_n_arguments[j]) {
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
