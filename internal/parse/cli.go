package parse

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
