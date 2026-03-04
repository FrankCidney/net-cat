package chat

import "time"

type Message struct {
	TimeSent time.Time
	Sender string
	Content string
}
