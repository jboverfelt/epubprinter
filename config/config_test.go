package config

import (
	"testing"
)

func TestParse_RequiresOutput(t *testing.T) {
	_, err := Parse([]string{"--listen", ":1234"})
	if err == nil {
		t.Fatal("expected error when output is missing")
	}
}
