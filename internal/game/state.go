package game

import (
	"fmt"
	"gopherquest/internal/entity"
	"gopherquest/internal/world"
	"math/rand"
)

type GameState struct {
	Dungeon *world.Dungeon
	Player  *entity.Player
	Message string
	Turn    int
	Lives   int
}

func NewGameState(dungeonWidth, dungeonHeight int) *GameState {
	dungeon := world.NewDungeon(dungeonWidth, dungeonHeight)

	// start player on walkable tile
	var player *entity.Player
	for {
		x, y := rand.Intn(dungeonWidth), rand.Intn(dungeonHeight)
		if dungeon.IsWalkable(x, y) {
			player = entity.NewPlayer(x, y)
			break
		}
	}

	return &GameState{
		Dungeon: dungeon,
		Player:  player,
		Message: "Welcome to GopherQuest! Use arrow keys to move",
		Turn:    0,
		Lives:   3,
	}
}

func (gs *GameState) MovePlayer(dx, dy int) {
	if gs.Player.Move(dx, dy, gs.Dungeon.IsWalkable) {
		gs.Turn++
		gs.Message = "player moved"

		// check for treasure
		if gs.Dungeon.CollectTreasure(gs.Player.X, gs.Player.Y) {
			gs.Player.Treasure++
			gs.Message = "you found treasure! total treasure: " + string(rune('0'+gs.Player.Treasure))
		}

		// check for trap
		if gs.Dungeon.TriggerTrap(gs.Player.X, gs.Player.Y) {
			var message string

			if gs.Player.Treasure > 0 {
				gs.Player.Treasure--
				treasureMsg := fmt.Sprintf(" you have dropped some treasure! total treasure: %d", gs.Player.Treasure)
				message = message + treasureMsg
			}

			if gs.Player.HP >= 2 {
				gs.Player.HP -= 2
				hpMsg := fmt.Sprintf(" you have taken damage! total hp: %d", gs.Player.HP)
				message = message + hpMsg
			} else if gs.Player.HP <= 0 {
				if gs.Lives > 0 {
					gs.Lives--
					livesMsg := fmt.Sprintf(" you have lost a life. %d lives remaining")
					message = message + livesMsg
					gs.Player.HP = gs.Player.MaxHP
				} else {
					
				}
			}

		}
	}
}
