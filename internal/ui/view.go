package ui

import (
	"gopherquest/internal/game"
	"gopherquest/internal/world"
	"strings"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	// stryles
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffffff"))

	wallStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666"))

	floorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#333333"))

	treasureStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#ffff00"))

	playerStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#00ff00")).Bold(true)

	messageStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#00ffff")).PaddingTop(1)
)

type Model struct {
	gameState *game.GameState
	width int
	height int
}

func NewModel() Model {
	return Model{
		gameState: game.NewGameState(40,15),
	}
}

// init bubble tea model
func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up","k":
			m.gameState.MovePlayer(0, -1)
		case "down", "j":
			m.gameState.MovePlayer(0, 1)
		case "left", "h":
			m.gameState.MovePlayer(-1, 0)
		case "right", "l":
			m.gameState.MovePlayer(1, 0)
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	
	return m, nil
}	

func (m Model) View() string {
	var sb strings.Builder

	title := titleStyle.Render("GopherQuest: The Burrows Below")
	sb.WriteString(title)
	sb.WriteString("\n\n")

	dungeon := m.gameState.Dungeon
	for y := 0; y < dungeon.Height; y++ {
		for x := 0; x < dungeon.Width; x++ {
			// Player position
			if x == m.gameState.Player.X && y == m.gameState.Player.Y {
				sb.WriteString(playerStyle.Render(m.gameState.Player.Symbol))
				continue
			}
			
			// Dungeon tiles
			tile := dungeon.Tiles[y][x]
			switch tile.Type {
			case world.TileWall:
				sb.WriteString(wallStyle.Render(tile.Symbol))
			case world.TileFloor:
				sb.WriteString(floorStyle.Render(tile.Symbol))
			case world.TileTreasure:
				sb.WriteString(treasureStyle.Render(tile.Symbol))
			}
		}
		sb.WriteString("\n")
	}
	
	// game info
	info := fmt.Sprintf("HP: %d/%d | Treasure: %d | Turn: %d", 
		m.gameState.Player.HP, 
		m.gameState.Player.MaxHP,
		m.gameState.Player.Treasure,
		m.gameState.Turn)
	sb.WriteString(infoStyle.Render(info))
	sb.WriteString("\n")
	
	// message
	sb.WriteString(messageStyle.Render(m.gameState.Message))
	sb.WriteString("\n\n")
	
	// controls
	sb.WriteString("Controls: ↑/↓/←/→ or h/j/k/l to move, q to quit")
	
	return sb.String()
}