package parse

import (
	"fmt"
	"slices"
)

func ValidateRequest(args []string) (string, int) {

	var (
		request   string
		arguments []string
	)

	request = args[0]
	ok, arg_count := GetRequestInfo(request)
	if !ok {
		return "Invalid request!!!!!", 0
	}

	for _, arg := range args[1:] {

		if IsFlag(arg) {
			break
		} else {
			arguments = append(arguments, arg)
		}
	}
	if len(arguments) != arg_count {
		return fmt.Sprintf("%q resquest only takes %d arguments!!!", request, arg_count), 0
	}

	return "", arg_count
}

func ValidateFlag(request string, args []string) (bool, string) {

	var (
		i              int
		j              int
		flag           string
		flags_detected []string
	)
	if request == "produce" || request == "subscribe" {

		i = 0
		for i < len(args) {

			j = i + 1
			flag = args[i]
			if IsFlag(flag) {

				if GetFlagInfo(flag) == 0 {
					return false, "Invalid flag!!!!!"
				}
				if j < len(args) {
					if !IsFlag(args[j]) {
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
				if j < len(args) {
					if !IsFlag(args[j]) {
						return false, "Too many arguments for flag!!"
					}
				}
				i++
			}
		}

	} else {
		return false, fmt.Sprintf("%q resquest takes no flags!!!", request)
	}

	return true, ""
}

func ValidateCommand(args []string) (bool, string) {

	var (
		msg              string
		ret              bool
		arg_count        int
		flag_n_arguments []string
	)

	if len(args) == 0 {
		return false, "No Command Given\nExample: ./client <ipc identifier> <command> <command arguments> <flag> <flag arguments>\n"
	}

	msg, arg_count = ValidateRequest(args)
	if arg_count == 0 {
		return false, msg
	}

	flag_n_arguments = args[(arg_count + 1):]
	if len(flag_n_arguments) > 0 {
		ret, msg = ValidateFlag(args[0], flag_n_arguments)
		if !ret {
			return false, msg
		}
	}

	return true, ""
}
