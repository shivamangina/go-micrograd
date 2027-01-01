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

func TestAdd(t *testing.T) {
	a := &micrograd.Value{Data: 2}
	b := &micrograd.Value{Data: 3}
	c := a.Add(b)
	t.Log("a + b =", c.Data, c)

	if want := 5.0; c.Data != want {
		t.Errorf("a + b = %v, want %v", c.Data, want)
	}
}
