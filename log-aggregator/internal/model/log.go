package model

import "time"

type LogEvent struct {
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source,omitempty"`
	Level     string    `json:"level,omitempty"`
	Message   string    `json:"message"`
}
