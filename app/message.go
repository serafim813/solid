package app

import "encoding/json"

type Message[T any] struct {
	Body T `json:"body"`
}

func NewMessage[T any](body T) *Message[T] {
	return &Message[T]{Body: body}
}

func (m *Message[T]) Marshal() ([]byte, error) {
	return json.Marshal(m)
}
