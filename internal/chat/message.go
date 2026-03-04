package chat

import "time"

type Message struct {
	TimeStamp time.Time
	Sender string
	Content string
}
