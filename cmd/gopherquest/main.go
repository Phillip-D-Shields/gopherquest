// cmd/gopherquest/main.go
package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/charmbracelet/bubbletea"

	"gopherquest/internal/ui"
)

func main() {
	// Seed the random number generator
	rand.Seed(time.Now().UnixNano())
	
	// Initialize the Bubble Tea model
	model := ui.NewModel()
	
	// Run the program
	p := tea.NewProgram(model, tea.WithAltScreen())
	if err := p.Start(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}