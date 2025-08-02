package mars

type Plateau struct {
	MaxX, MaxY int
}

func NewPlateau(maxX, maxY int) Plateau {
	return Plateau{MaxX: maxX, MaxY: maxY}
}
