// Package logger provides tests for logging.
package logger

import (
	"testing"
)

func TestNew(t *testing.T) {
	log := New("info")
	if log == nil {
		t.Fatal("New() returned nil")
	}
}

func TestNewWithLevels(t *testing.T) {
	for _, level := range []string{"debug", "info", "warn", "error", "invalid"} {
		log := New(level)
		if log == nil {
			t.Errorf("New(%s) returned nil", level)
		}
	}
}

func TestWithComponent(t *testing.T) {
	log := New("info")
	componentLog := log.WithComponent("test")

	if componentLog == nil {
		t.Error("WithComponent() returned nil")
	}
}

func TestLoggerPrintf(t *testing.T) {
	log := New("info")
	log.Printf("test message: %s", "value")
}

func TestLoggerInfof(t *testing.T) {
	log := New("info")
	log.Infof("info message: %s", "test")
}

func TestLoggerWarnf(t *testing.T) {
	log := New("warn")
	log.Warnf("warning message: %s", "test")
}

func TestLoggerErrorf(t *testing.T) {
	log := New("error")
	log.Errorf("error message: %s", "test")
}

func TestLoggerDebugf(t *testing.T) {
	log := New("debug")
	log.Debugf("debug message: %s", "test")
}

func TestLoggerInfo(t *testing.T) {
	log := New("info")
	log.Info().Msg("test")
}

func TestLoggerWarn(t *testing.T) {
	log := New("warn")
	log.Warn().Msg("test")
}

func TestLoggerError(t *testing.T) {
	log := New("error")
	log.Error().Msg("test")
}

func TestLoggerDebug(t *testing.T) {
	log := New("debug")
	log.Debug().Msg("test")
}

func TestLoggerMethods(t *testing.T) {
	log := New("info")
	log.Debug()
	log.Info()
	log.Warn()
	log.Error()
}

func TestLoggerOutput(t *testing.T) {
	log := New("info")
	_ = log.Logger
}

func TestNewMultiple(t *testing.T) {
	logs := []*Logger{
		New("debug"),
		New("info"),
		New("warn"),
		New("error"),
	}

	for _, log := range logs {
		if log == nil {
			t.Error("Logger should not be nil")
		}
	}
}
