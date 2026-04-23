package logger

import (
	"fmt"
	"os"
)

func Info(format string, args ...any) {
	if os.Getenv("GO_ENV") == "test" {
		return
	}
	fmt.Printf(format+"\n", args...)
}

func Error(format string, args ...any) {
	if os.Getenv("GO_ENV") == "test" {
		return
	}
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}
