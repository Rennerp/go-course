package exercise01

import "testing"

func TestSubtotal(t *testing.T) {
	got := Subtotal(4, 12.5)
	want := 50.0

	if got != want {
		t.Fatalf("got %.2f want %.2f", got, want)
	}
}
