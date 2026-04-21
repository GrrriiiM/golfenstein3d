package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"golfenstein3d/src/internal/engine"
	"golfenstein3d/src/internal/game"
)

func main() {
	// Resolve the asset base directory relative to this source file so the
	// executable can run from any working directory.
	_, selfFile, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "error: could not determine source path")
		os.Exit(1)
	}

	// selfFile points to src/cmd/golfenstein3d/main.go; src root is ../../.
	srcRoot := filepath.Join(filepath.Dir(selfFile), "..", "..")
	assetsDir := srcRoot

	game.PrepareConsole()

	img, err := game.NewImage(assetsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading sprites: %v\n", err)
		os.Exit(1)
	}

	hudPath := filepath.Join(assetsDir, "imgs", "hud.png")
	screen, err := game.NewScreen(img, hudPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating screen: %v\n", err)
		os.Exit(1)
	}

	server := engine.NewServer()
	command := game.NewCommand()

	mapFile := filepath.Join(assetsDir, "maps_pattern", "map_1_level_1.txt")
	g, err := game.NewGame(command, screen, server, mapFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading map: %v\n", err)
		os.Exit(1)
	}

	g.Start()
}
