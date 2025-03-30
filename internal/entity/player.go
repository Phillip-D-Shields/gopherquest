package entity

type Player struct {
	X, Y int
	Symbol string
	HP int
	MaxHP int
	Treasure int
}

func NewPlayer(x, y int) *Player {
	return &Player{
		X: x,
		Y: y,
		Symbol: "👾",
		HP: 10,
		MaxHP: 10,
		Treasure: 0,
	}
}

func (p *Player) Move(dx, dy int, isValid func(x,y int) bool) bool {
	newX := p.X + dx
	newY := p.Y + dy

	if isValid(newX, newY) {
		p.X = newX
		p.Y = newY
		return true
	}
	return false
}