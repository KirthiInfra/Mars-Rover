package mars

type Plateau struct {
	MaxX, MaxY int
}

func NewPlateau(maxX, maxY int) Plateau {
	return Plateau{MaxX: maxX, MaxY: maxY}
}

type Direction rune

const (
	North Direction = 'N'
	East  Direction = 'E'
	South Direction = 'S'
	West  Direction = 'W'
)

type Rover struct {
	X, Y        int
	Dir         Direction
	PlateauArea Plateau
}

func NewRover(x, y int, dir Direction, p Plateau) *Rover {
	return &Rover{X: x, Y: y, Dir: dir, PlateauArea: p}
}

func (r *Rover) Move() {
    if r.Dir == North {
        r.Y++
	}
	if r.Dir == East {
		r.X++
	}
	if r.Dir == South {
		r.Y--
	}
	if r.Dir == West {
		r.X--
	}
}
