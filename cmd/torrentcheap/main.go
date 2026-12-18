package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"torrentcheap-tui/internal/keyring"
	"torrentcheap-tui/internal/tui"
)

var version = "dev"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("torrentcheap", version)
		return
	}

	if len(os.Args) == 2 && os.Args[1] == "--logout" {
		if err := keyring.Clear(); err != nil {
			fmt.Fprintln(os.Stderr, "Could not clear saved session")
			os.Exit(1)
		}
		fmt.Println("Saved session removed")
		return
	}
	m := tui.New(os.Getenv("TC_EMAIL"), version)
	if _, e := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
