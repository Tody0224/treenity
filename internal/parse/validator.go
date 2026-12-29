package parse

import (
	"fmt"
	"slices"
)

func ValidateRequest(args []string) (string, int) {
	if len(args) == 0 {
		return "No Command Given\nExample: ./client <ipc identifier> <command> <command arguments> <flag> <flag arguments>\n", 0
	}

	request := args[0]
	ok, arg_count := GetRequestInfo(request)
	if !ok {
		return "Invalid request!!!!!", 0
	}

	var arguments []string
	for _, arg := range args[1:] {
		if IsFlag(arg) {
			break
		}
		arguments = append(arguments, arg)
	}

	if len(arguments) != arg_count {
		return fmt.Sprintf("%q request only takes %d arguments!!!", request, arg_count), 0
	}

	return "", arg_count
}

func ValidateFlag(request string, args []string) (bool, string) {
	if request != "produce" && request != "subscribe" {
		return false, fmt.Sprintf("%q request takes no flags!!!", request)
	}

	var flags_detected []string
	i := 0
	for i < len(args) {
		flag := args[i]
		if !IsFlag(flag) {
			return false, fmt.Sprintf("Unexpected positional argument %q after flags", flag)
		}

		flagKind := GetFlagInfo(flag)
		if flagKind == 0 {
			return false, "Invalid flag!!!!!"
		}

		if slices.Contains(flags_detected, flag) {
			return false, fmt.Sprintf("Duplicated %q flag", flag)
		}
		flags_detected = append(flags_detected, flag)

		if flagKind == 1 { // --raw
			i++
			continue
		}

		// --prefix ou --offset exigem valor
		if i+1 >= len(args) || IsFlag(args[i+1]) {
			return false, fmt.Sprintf("Missing arguments for %q flag", flag)
		}
		i += 2
	}

	return true, ""
}

func ValidateCommand(args []string) (bool, string) {
	if len(args) == 0 {
		return false, "No Command Given\nExample: ./client <ipc identifier> <command> <command arguments> <flag> <flag arguments>\n"
	}

	ok, arg_count := GetRequestInfo(args[0])
	if !ok {
		return false, "Invalid request!!!!!"
	}

	msg, _ := ValidateRequest(args)
	if msg != "" {
		return false, msg
	}

	flag_n_arguments := args[(arg_count + 1):]
	if len(flag_n_arguments) > 0 {
		ret, msg := ValidateFlag(args[0], flag_n_arguments)
		if !ret {
			return false, msg
		}
	}

	return true, ""
}
