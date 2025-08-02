package mars

import "testing"

func TestPlateauCreation(t *testing.T) {
	p := NewPlateau(5, 5)
	if p.MaxX != 5 || p.MaxY != 5 {
		t.Errorf("plateau should be 5x5, got %dx%d", p.MaxX, p.MaxY)
	}
}
