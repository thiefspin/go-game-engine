package engine

import (
	"encoding/json"
	"fmt"

	"github.com/thiefspin/go-game-engine/internal/story"
)

type GameEngine struct {
	Name string
	Version string
	Story *story.Story
}

func New(name string, version string) *GameEngine {
	return &GameEngine {
		name,
		version,
		nil,
	}
}

func (ge *GameEngine) PrintState() {
	out, _ := json.MarshalIndent(ge, "", " ")
	fmt.Println(string(out))
}

func (ge *GameEngine) PrintStart() {
	fmt.Println("Starting Game Engine...")
	fmt.Printf("Name: %s\n", ge.Name)
	fmt.Printf("Version: %s\n", ge.Version)
}

func (ge *GameEngine) LoadStoryFile(storyFile []byte) error {
	var story story.Story
	err := json.Unmarshal(storyFile, &story)
	if err != nil {
		return err
	}
	ge.Story = &story 
	return nil
}


func StartEngine() {
  fmt.Println("Engine...")
}

