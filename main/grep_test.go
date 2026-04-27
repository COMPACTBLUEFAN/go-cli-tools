package main

import (
	"testing"
)

func TestGrep(t *testing.T) {
	lines := []string{"hello, world", "so bar", "hello go", "test"}
	result := Grep(lines, "hello")
	if len(result) != 2 {
		t.Errorf("Expected 2 results, got %d", len(result))
	}
}
