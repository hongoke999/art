package tests

import (
	"testing"
)

func TestPlaceholder(t *testing.T) {
	expected := "Test"
	actual := "Test"
	if actual != expected {
		t.Errorf("Expected %s but got %s", expected, actual)
	}
}
