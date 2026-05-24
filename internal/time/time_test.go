package time

import "testing"

func TestReverseTime(t *testing.T) {
	gotH, gotM := ReverseTime(2, 45)
	if gotH != 10 || gotM != 15 {
		t.Fatalf("got (%d, %d), want (10, 15)", gotH, gotM)
	}
	gotH, gotM = ReverseTime(6, 0)
	if gotH != 6 || gotM != 0 {
		t.Fatalf("got (%d, %d), want (6, 0)", gotH, gotM)
	}
}