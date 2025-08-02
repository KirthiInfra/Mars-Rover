package mars

import "testing"

func TestPlateauCreation(t *testing.T) {
	p := NewPlateau(5, 5)
	if p.MaxX != 5 || p.MaxY != 5 {
		t.Errorf("plateau should be 5x5, got %dx%d", p.MaxX, p.MaxY)
	}
}

func TestRoverInitialization(t *testing.T) {
    plateau := NewPlateau(5,5)
    rover := NewRover(1, 2, North, plateau)
    if rover.X != 1 || rover.Y != 2 || rover.Dir != North {
        t.Errorf("Expected 1,2,N; got %d,%d,%c", rover.X, rover.Y, rover.Dir)
    }
}

func TestRoverInitializationWithDirectionEast(t *testing.T) {
    plateau := NewPlateau(5,5)
    rover := NewRover(1, 2, East, plateau)
    if rover.X != 1 || rover.Y != 2 || rover.Dir != East {
        t.Errorf("Expected 1,2,E; got %d,%d,%c", rover.X, rover.Y, rover.Dir)
    }
}

func TestRoverInitializationWithDirectionSouth(t *testing.T) {
	plateau := NewPlateau(5, 5)
	rover := NewRover(1, 2, South, plateau)
	if rover.X != 1 || rover.Y != 2 || rover.Dir != South {
		t.Errorf("Expected 1,2,S; got %d,%d,%c", rover.X, rover.Y, rover.Dir)
	}
}

func TestRoverInitializationWithDirectionWest(t *testing.T) {
	plateau := NewPlateau(5, 5)
	rover := NewRover(1, 2, West, plateau)
	if rover.X != 1 || rover.Y != 2 || rover.Dir != West {
		t.Errorf("Expected 1,2,W; got %d,%d,%c", rover.X, rover.Y, rover.Dir)
	}
}

func TestRoverMoveForwardNorth(t *testing.T) {
    plateau := NewPlateau(5, 5)
    rover := NewRover(1, 2, North, plateau)
    rover.Move()
    if rover.X != 1 || rover.Y != 3 {
        t.Errorf("Moving N: expected (1, 3) but got (%d,%d)", rover.X, rover.Y)
    }
}

func TestRoverMoveForwardEast(t *testing.T) {
    plateau := NewPlateau(5, 5)
    rover := NewRover(1, 2, East, plateau)
    rover.Move()
    if rover.X != 2 || rover.Y != 2 {
        t.Errorf("Moving E: expected (2, 2) got (%d,%d)", rover.X, rover.Y)
    }
}

func TestRoverMoveForwardSouth(t *testing.T) {
    plateau := NewPlateau(5, 5)
    rover := NewRover(1, 2, South, plateau)
    rover.Move()
    if rover.X != 1 || rover.Y != 1 {
        t.Errorf("Moving S: expected (1, 1) got (%d,%d)", rover.X, rover.Y)
    }
}

func TestRoverMoveForwardWest(t *testing.T) {
    plateau := NewPlateau(5, 5)
    rover := NewRover(1, 2, West, plateau)
    rover.Move()
    if rover.X != 0 || rover.Y != 2 {
        t.Errorf("Moving W: expected (0, 2) got (%d,%d)", rover.X, rover.Y)
    }
}

func TestRoverMoveTowardsAllDirections(t *testing.T) {
    plateau := NewPlateau(5,5)
    cases := []struct{
        x, y int
        d Direction
        expectedX, expectedY int
    }{
        {1, 2, North, 1, 3},
		{1, 2, South, 1, 1},
        {1, 2, East, 2, 2},
        {1, 2, West, 0, 2},
    }
    for _, c := range cases {
        r := NewRover(c.x, c.y, c.d, plateau)
        r.Move()
        if r.X != c.expectedX || r.Y != c.expectedY {
            t.Errorf("Direction %c: want %d,%d got %d,%d", c.d, c.expectedX, c.expectedY, r.X, r.Y)
        }
    }
}

func TestRoverTurnLeftFromNorthDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,North,plateau)
    r.TurnLeft()
    if r.Dir != West {
        t.Errorf("Expected West, got %c", r.Dir)
    }
}

func TestRoverTurnLeftFromWestDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,West,plateau)
    r.TurnLeft()
    if r.Dir != South {
        t.Errorf("Expected South, got %c", r.Dir)
    }
}


func TestRoverTurnLeftFromSouthDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,South,plateau)
    r.TurnLeft()
    if r.Dir != East {
        t.Errorf("Expected East, got %c", r.Dir)
    }
}

func TestRoverTurnLeftFromEastDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,East,plateau)
    r.TurnLeft()
    if r.Dir != North {
        t.Errorf("Expected North, got %c", r.Dir)
    }
}

func TestRoverTurnLeftInAllDirections(t *testing.T) {
    plateau := NewPlateau(5,5)
    cases := []struct{
        x, y int
        d Direction
        expectedDirection Direction
    }{
        {1, 2, North, West},
        {1, 2, West, South},
		{1, 2, South, East},
		{1, 2, East, North},
    }
    for _, c := range cases {
        r := NewRover(c.x, c.y, c.d, plateau)
        r.TurnLeft()
        if r.Dir !=  c.expectedDirection{
            t.Errorf("expected direction %q, but got %q", c.expectedDirection, c.d)
        }
    }
}

func TestRoverTurnRightFromNorthDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,North,plateau)
    r.TurnRight()
    if r.Dir != East {
        t.Errorf("Expected East, got %c", r.Dir)
    }
}

func TestRoverTurnRightFromEastDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,East,plateau)
    r.TurnRight()
    if r.Dir != South {
        t.Errorf("Expected South, got %c", r.Dir)
    }
}

func TestRoverTurnRightFromSouthDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,South,plateau)
    r.TurnRight()
    if r.Dir != West {
        t.Errorf("Expected West, got %c", r.Dir)
    }
}

func TestRoverTurnRightFromWestDirection(t *testing.T) {
    plateau := NewPlateau(5,5)
    r := NewRover(1,1,West,plateau)
    r.TurnRight()
    if r.Dir != North {
        t.Errorf("Expected North, got %c", r.Dir)
    }
}

func TestRoverTurnRightInAllDirections(t *testing.T) {
    plateau := NewPlateau(5,5)
    cases := []struct{
        x, y int
        d Direction
        expectedDirection Direction
    }{
        {1, 2, North, East},
        {1, 2, East, South},
		{1, 2, South, West},
		{1, 2, West, North},
    }
    for _, c := range cases {
        r := NewRover(c.x, c.y, c.d, plateau)
        r.TurnRight()
        if r.Dir !=  c.expectedDirection{
            t.Errorf("expected direction %q, but got %q", c.expectedDirection, c.d)
        }
    }
}

func TestExecuteWithARover(t *testing.T) {
    p := NewPlateau(5,5)
    r := NewRover(1,2,North,p)
    r.Execute("LMLMLMLMM")
    if r.X != 1 || r.Y != 3 || r.Dir != North {
        t.Errorf("Expected 1 3 N, but  got %d %d %c", r.X, r.Y, r.Dir)
    }
}

func TestExecuteWithMultipleRovers(t *testing.T) {
    p := NewPlateau(5,5)
    r1 := NewRover(1,2,North,p)
    r1.Execute("LMLMLMLMM")
    if r1.X != 1 || r1.Y != 3 || r1.Dir != North {
        t.Errorf("Expected 1 3 N, but  got %d %d %c", r1.X, r1.Y, r1.Dir)
    }
	r2 := NewRover(3,3,East,p)
    r2.Execute("MMRMMRMRRM")
    if r2.X != 5 || r2.Y != 1 || r2.Dir != East {
        t.Errorf("Expected 1 3 N, but  got %d %d %c", r2.X, r2.Y, r2.Dir)
    }
}
