package logger

import (
	"os"
	"strings"
)

func Init(level string, filePath string) {
	switch strings.ToUpper(level) {
	case "DEBUG":
		curLevel = DEBUG
	case "INFO":
		curLevel = INFO
	case "WARN":
		curLevel = WARN
	case "ERROR":
		curLevel = ERROR
	}
	if filePath != "" {
		if err := os.MkdirAll(dirOf(filePath), 0o755); err == nil {
			f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err == nil {
				file = f
			}
		}
	}
}

type Logger struct{ prefix []any }

func With(kv ...any) Logger { return Logger{prefix: kv} }

func (l Logger) Debug(msg string, kv ...any) { l.log(DEBUG, msg, kv...) }
func (l Logger) Info(msg string, kv ...any)  { l.log(INFO, msg, kv...) }
func (l Logger) Warn(msg string, kv ...any)  { l.log(WARN, msg, kv...) }
func (l Logger) Error(msg string, kv ...any) { l.log(ERROR, msg, kv...) }
