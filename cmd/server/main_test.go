// Package main provides tests for server.
package main

import (
	"testing"
)

func TestGetBuildInfo(t *testing.T) {
	bi := GetBuildInfo()
	if bi.Version == "" {
		t.Error("Version should be set")
	}
}
