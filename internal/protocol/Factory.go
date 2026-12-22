package protocol

func CreateFrame(reqtype uint8, payload []byte) Frame {
	return Frame{
		ReqType: reqtype,
		Payload: payload,
	}
}

func CreateCreateReq(replyfifo string, topic string) Create {
	return Create{
		ReplyFIFO: replyfifo,
		Topic:     topic,
	}
}

func CreateListReq(replyfifo string) List {
	return List{ReplyFIFO: replyfifo}
}

func CreateInfoReq(replyfifo string, clientid string) Info {
	return Info{
		ReplyFIFO: replyfifo,
		ClientID:  clientid,
	}
}

func CreateProduceReq(topic string, key []byte, value []byte) Produce {
	return Produce{
		Topic: topic,
		Key:   key,
		Value: value,
	}
}

func CreateSubscribeReq(topic string, clientid string, prefix string, consumerfifo string, offset uint32) Subscribe {
	return Subscribe{
		Topic:        topic,
		ClientID:     clientid,
		Prefix:       prefix,
		ConsumerFIFO: consumerfifo,
		Offset:       offset,
	}
}
