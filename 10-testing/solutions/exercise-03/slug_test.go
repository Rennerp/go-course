package exercise03

import "testing"

func BenchmarkSlugify(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Slugify("  Premium USB Hub  ")
	}
}
