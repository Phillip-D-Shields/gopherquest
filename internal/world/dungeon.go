package world

import (
	"math/rand"
)

type TileType int

const (
	TileWall TileType = iota
	TileFloor
	TileTreasure
	TileTrap
)

type Tile struct {
	Type TileType
	Symbol string
	Walkable bool
}

type Dungeon struct {
	Width int
	Height int
	Tiles [][]Tile
}

func NewDungeon(width, height int) *Dungeon {
	d := &Dungeon{
		Width: width,
		Height: height,
		Tiles: make([][]Tile, height),
	}

	// init walls
	for y:= 0; y < height; y++ {
		d.Tiles[y] = make([]Tile, width)
		for x := 0; x < width; x++ {
			d.Tiles[y][x] = Tile{
				Type: TileWall,
				Symbol: "⚰️",
				Walkable: false,
			}
		}
	}

	// simple room in center
	roomWidth, roomHeight := width/2, height/2
	startX, startY := width/4, height/4

	for y := startY; y < startY + roomHeight; y++ {
		for x := startX; x < startX + roomWidth; x++ {
			d.Tiles[y][x] = Tile{
				Type: TileFloor,
				Symbol: "_",
				Walkable: true,
			}
		}
	}

	// some random treasure
	for i := 0; i < 5; i++ {
		x := startX + rand.Intn(roomWidth)
		y := startY + rand.Intn(roomHeight)
		d.Tiles[y][x] = Tile{
			Type: TileTreasure,
			Symbol: "*",
			Walkable: true,
		}
	}

	// some random traps
	for j := 0; j < 4; j++ {
		x := startX + rand.Intn(roomWidth)
		y := startY + rand.Intn(roomHeight)
		d.Tiles[y][x] = Tile{
			Type: TileTrap,
			Symbol: "_",
			Walkable: true,
		}
	}

	return d
}

func (d *Dungeon) IsWalkable(x,y int) bool {
	if x < 0 || y < 0 || x >= d.Width || y >= d.Height {
		return false
	}
	return d.Tiles[y][x].Walkable
}

func (d *Dungeon) CollectTreasure(x,y int) bool {
	if x < 0 || y < 0 || x >= d.Width || y >= d.Height {
		return false
	}

	if d.Tiles[y][x].Type == TileTreasure {
		d.Tiles[y][x] = Tile{
			Type: TileFloor,
			Symbol: "_",
			Walkable: true,
		}
		return true
	}
	return false
}

func (d *Dungeon) TriggerTrap(x,y int) bool {
	if x < 0 || y < 0 || x >= d.Width || y >= d.Height {
		return false
	}

	if d.Tiles[y][x].Type == TileTrap {
		d.Tiles[y][x] = Tile{
			Type: TileFloor,
			Symbol: "💀",
			Walkable: false,
		}
		return true
	}
	return false
}