package exercise02

import "testing"

func TestNormalizeStatus(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "trim", input: " paid ", want: "PAID"},
		{name: "empty", input: "", want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeStatus(tc.input); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
