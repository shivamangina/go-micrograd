package tests

import (
	"testing"

	"github.com/shivamangina/go-micrograd/micrograd"
)

func TestF(t *testing.T) {
	got := micrograd.F(3)
	t.Log("F(3) =", got)

	if want := 20.0; got != want {
		t.Errorf("F(3) = %v, want %v", got, want)
	}
}
