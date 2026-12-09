package logger

import (
	"os"
	"sync"
)

type Logger struct {
	prefix []any
}

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

var (
	curLevel = INFO
	mu       sync.Mutex
	file     *os.File
)
