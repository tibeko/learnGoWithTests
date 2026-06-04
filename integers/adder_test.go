package integers

import "testing"

func TestAdder(t *testing.T) {
	sum := Add(2, 2)
	excpected := 4

	if sum != excpected {
		t.Errorf("excpected '%d' but got '%d'", excpected, sum)
	}
}
