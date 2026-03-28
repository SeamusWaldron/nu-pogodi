package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"nu-pogodi/audio"
	"nu-pogodi/game"
	"nu-pogodi/internal/assets"
)

func main() {
	assets.Init()

	// Find sounds directory relative to executable or working directory
	soundDir := "sounds"
	if _, err := os.Stat(soundDir); os.IsNotExist(err) {
		exe, _ := os.Executable()
		soundDir = filepath.Join(filepath.Dir(exe), "sounds")
	}
	audio.Init(soundDir)

	ebiten.SetWindowSize(game.WindowW, game.WindowH)
	ebiten.SetWindowTitle("Ну, погоди!")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	g := game.New()
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
