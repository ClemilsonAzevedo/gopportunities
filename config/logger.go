package config

import (
	"io"
	"log"
	"os"
)

type Logger struct {
	debug   *log.Logger
	info    *log.Logger
	warning *log.Logger
	err     *log.Logger
	writer  io.Writer
}

func NewLogger() *Logger {
	writer := io.Writer(os.Stdout)

	debug := log.New(writer, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
	info := log.New(writer, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	warning := log.New(writer, "WARNING: ", log.Ldate|log.Ltime|log.Lshortfile)
	err := log.New(writer, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	return &Logger{
		writer:  writer,
		debug:   debug,
		info:    info,
		warning: warning,
		err:     err,
	}
}

// Create non-formated Logs
func (l *Logger) Debug(v ...any) {
	l.debug.Println(v...)
}

func (l *Logger) Info(v ...any) {
	l.info.Println(v...)
}

func (l *Logger) Warning(v ...any) {
	l.warning.Println(v...)
}

func (l *Logger) Error(v ...any) {
	l.err.Println(v...)
}

// Create formated Logs
func (l *Logger) Debugf(format string, v ...any) {
	l.debug.Printf(format, v...)
}

func (l *Logger) Infof(format string, v ...any) {
	l.info.Printf(format, v...)
}

func (l *Logger) Warningf(format string, v ...any) {
	l.warning.Printf(format, v...)
}

func (l *Logger) Errorf(format string, v ...any) {
	l.err.Printf(format, v...)
}
