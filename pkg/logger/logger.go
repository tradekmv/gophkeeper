// Package logger provides structured logging with zerolog.
package logger

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Logger wraps zerolog.Logger.
type Logger struct {
	*zerolog.Logger
}

// New creates a new Logger.
func New(level string) *Logger {
	var output io.Writer = os.Stdout

	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}

	zerolog.TimeFieldFormat = time.RFC3339

	if lvl <= zerolog.DebugLevel {
		output = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	}

	log := zerolog.New(output).Level(lvl).With().Timestamp().Caller().Logger()
	return &Logger{&log}
}

// WithComponent returns a logger with component field.
func (l *Logger) WithComponent(name string) *Logger {
	newLog := l.With().Str("component", name).Logger()
	return &Logger{&newLog}
}

// Debugf formats and logs at debug level.
func (l *Logger) Debugf(format string, args ...any) {
	if l.GetLevel() <= zerolog.DebugLevel {
		l.Debug().Msgf(format, args...)
	}
}

// Infof formats and logs at info level.
func (l *Logger) Infof(format string, args ...any) {
	l.Info().Msgf(format, args...)
}

// Warnf formats and logs at warn level.
func (l *Logger) Warnf(format string, args ...any) {
	l.Warn().Msgf(format, args...)
}

// Errorf formats and logs at error level.
func (l *Logger) Errorf(format string, args ...any) {
	l.Error().Msgf(format, args...)
}

// Fatalf formats and logs at fatal level, then exits.
func (l *Logger) Fatalf(format string, args ...any) {
	l.Fatal().Msgf(format, args...)
}

// Printf logs formatted message.
func (l *Logger) Printf(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
}
