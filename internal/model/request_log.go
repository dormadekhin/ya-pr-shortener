package model

import "time"

type RequestLog struct {
	URI      string
	Method   string
	Status   int
	Size     int
	Duration time.Duration
}
