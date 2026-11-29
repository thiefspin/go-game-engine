package main

import (
	"fmt"

	"github.com/thiefspin/go-game-engine/internal/engine"
	"github.com/thiefspin/go-game-engine/internal/io"
)

func main() {
	fmt.Println("Game Service Starting...")
	engine := engine.New("Exmaple CLI Game", "0.0.1")
	bytes, err := io.ReadFile("data/sample_game_file.json")
	if err != nil {
		panic(err)
	}
	engine.LoadStoryFile(bytes)
	engine.PrintState()
}
