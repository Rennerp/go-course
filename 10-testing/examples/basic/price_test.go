package basic

import "testing"

func TestTotal(t *testing.T) {
	got := Total(3, 19.99)
	want := 59.97

	if got != want {
		t.Fatalf("got %.2f want %.2f", got, want)
	}
}

func TestNormalizeStatus(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "trim and uppercase", input: " paid ", want: "PAID"},
		{name: "already clean", input: "READY", want: "READY"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeStatus(tc.input); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func BenchmarkSlugify(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Slugify("  Premium USB Hub  ")
	}
}
