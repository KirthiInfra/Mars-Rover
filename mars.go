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
	switch r.Dir {
	case North :
		r.Y++
	case South :
		r.Y--
	case East :
		r.X++
	case West :
		r.X--
	}
}

func (r *Rover) TurnLeft() {
	switch r.Dir {
	case North:
		r.Dir = West
	case West:
		r.Dir = South
	case South:
		r.Dir = East
	case East:
		r.Dir = North
	}
}

func (r *Rover) TurnRight() {
	if r.Dir == North {
		r.Dir = East
	} else if r.Dir == East {
		r.Dir = South
	} else if r.Dir == South {
		r.Dir = West
	} else {
		r.Dir = North
	}
}
