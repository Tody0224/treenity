package parse

import (
	"strings"
)

func IsFlag(str string) bool {
	return strings.HasPrefix(str, "--")
}

func GetFlagInfo(str string) int {
	switch str {
	case "--raw":
		return 1
	case "--prefix", "--offset":
		return 2
	default:
		return 0
	}
}

func GetRequestInfo(str string) (bool, int) {

	var valid_requests map[string]int = map[string]int{

		"create":    1,
		"list":      0,
		"produce":   1,
		"subscribe": 2,
		"info":      1,
	}
	_, ok := valid_requests[str]
	if !ok {
		return false, 0
	}
	return true, valid_requests[str]
}
