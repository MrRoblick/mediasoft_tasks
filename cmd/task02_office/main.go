package main

import (
	"mediasoft_tasks/internal/registry"
	"mediasoft_tasks/internal/ui"
)

func main() {
	repo := registry.NewMemoryRegistry(512)
	consoleApp := ui.NewConsoleUI(repo)
	consoleApp.Run()
}
