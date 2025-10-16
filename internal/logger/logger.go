package logger

import (
	"fmt"
	"io"
	"os"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

var levelEmojis = map[Level]string{
	DEBUG: "🔍",
	INFO:  "ℹ️",
	WARN:  "⚠️",
	ERROR: "❌",
}

var levelNames = map[Level]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
}

type Logger struct {
	output io.Writer
	level  Level
}

func New(output io.Writer, level Level) *Logger {
	return &Logger{
		output: output,
		level:  level,
	}
}

func Default() *Logger {
	return New(os.Stdout, INFO)
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("15:04:05")
	emoji := levelEmojis[level]
	levelName := levelNames[level]
	message := fmt.Sprintf(format, args...)

	fmt.Fprintf(l.output, "[%s] %s %s: %s\n", timestamp, emoji, levelName, message)
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}
