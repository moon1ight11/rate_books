package logger

import (
	"fmt"
	"log"
	"strings"
	"time"
)

func (l Logger) log(lvl Level, msg string, kv ...any) {
	if lvl < curLevel {
		return
	}
	ts := time.Now().UTC().Format(time.RFC3339)
	var sb strings.Builder
	fmt.Fprintf(&sb, "[%s] [%s] ", ts, levelStr(lvl))
	for i := 0; i < len(l.prefix); i += 2 {
		fmt.Fprintf(&sb, "[%v] ", l.prefix[i+1])
	}
	sb.WriteString(msg)
	for i := 0; i+1 < len(kv); i += 2 {
		fmt.Fprintf(&sb, " %v=%v", kv[i], kv[i+1])
	}
	line := sb.String()

	mu.Lock()
	defer mu.Unlock()
	log.Print(line)
	if file != nil && lvl != DEBUG {
		_, _ = file.WriteString(line + "\n")
	}
}

func levelStr(l Level) string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	default:
		return "ERROR"
	}
}

func dirOf(p string) string {
	i := strings.LastIndex(p, "/")
	if i <= 0 {
		return "."
	}
	return p[:i]
}
