package iteration

import "testing"

func TestRepeat(t *testing.T) {
	repeated := Repeat("a")
	excpected := "aaaaa"

	if repeated != excpected {
		t.Errorf("expected %q but got %q", excpected, repeated)
	}
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a")
	}
}
