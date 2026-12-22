package protocol

type Frame struct {
	ReqType uint8
	Payload []byte
}

type Create struct {
	ReplyFIFO string
	Topic     string
}

type List struct {
	ReplyFIFO string
}

type Info struct {
	ReplyFIFO string
	ClientID  string
}

type Produce struct {
	Topic string
	Key   []byte
	Value []byte
}

type Subscribe struct {
	Topic        string
	ClientID     string
	Prefix       string
	ConsumerFIFO string
	Offset       uint32
}
