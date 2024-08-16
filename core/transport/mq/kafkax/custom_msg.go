package kafkax

import "encoding/json"

type MsgContainer map[string]any

type CustomMessage struct {
	Header  MsgContainer `json:"header"`
	Payload MsgContainer `json:"payload"`
}

func NewMessage(ms ...map[string]any) *CustomMessage {
	if len(ms) <= 0 {
		return &CustomMessage{
			Header:  make(map[string]any),
			Payload: make(map[string]any),
		}
	}
	if len(ms) == 1 {
		return &CustomMessage{
			Header:  make(map[string]any),
			Payload: ms[0],
		}
	}
	return &CustomMessage{
		Header:  ms[1],
		Payload: ms[0],
	}
}

func (m *CustomMessage) NewPubMsg(key []byte) *PubMsg {
	bs, _ := json.Marshal(m)
	return &PubMsg{
		key:   key,
		value: bs,
	}
}

type PubMsg struct {
	key   []byte // 消息key
	value []byte // 消息内容
}

type PubResult struct {
	err    error
	srcMsg *PubMsg
}

func MQMsgBuilder(key, value []byte) *PubMsg {
	return &PubMsg{
		key:   key,
		value: value,
	}
}

func (pm *PubMsg) Key() []byte {
	return pm.key
}

func (pm *PubMsg) Value() []byte {
	return pm.value
}

func (pr *PubResult) Error() error {
	return pr.err
}

func (pr *PubResult) SrcMsg() *PubMsg {
	return pr.srcMsg
}

func (pr *PubResult) SetError(err error) {
	pr.err = err
}

func (pr *PubResult) SetSrcMsg(key, value []byte) {
	pr.srcMsg = &PubMsg{key: key, value: value}
}
