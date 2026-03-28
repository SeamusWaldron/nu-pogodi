// Package audio handles sound effects for Nu Pogodi.
package audio

import (
	"bytes"
	"log"
	"os"
	"path/filepath"

	eaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
)

const sampleRate = 44100

var (
	context     *eaudio.Context
	collectData []byte
	eggData     []byte
	gameOverData []byte
	lifeDownData []byte
)

func Init(soundDir string) {
	context = eaudio.NewContext(sampleRate)

	var err error
	collectData, err = os.ReadFile(filepath.Join(soundDir, "collect.mp3"))
	if err != nil {
		log.Printf("audio: collect.mp3 not found: %v", err)
	}
	eggData, err = os.ReadFile(filepath.Join(soundDir, "egg.mp3"))
	if err != nil {
		log.Printf("audio: egg.mp3 not found: %v", err)
	}
	gameOverData, err = os.ReadFile(filepath.Join(soundDir, "gameOver.mp3"))
	if err != nil {
		log.Printf("audio: gameOver.mp3 not found: %v", err)
	}
	lifeDownData, err = os.ReadFile(filepath.Join(soundDir, "lifeDown.mp3"))
	if err != nil {
		log.Printf("audio: lifeDown.mp3 not found: %v", err)
	}
}

func PlayCollect() { play(collectData) }
func PlayLifeDown() { play(lifeDownData) }
func PlayGameOver() { play(gameOverData) }

func play(data []byte) {
	if len(data) == 0 || context == nil {
		return
	}
	stream, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(data))
	if err != nil {
		log.Printf("audio decode: %v", err)
		return
	}
	player, err := context.NewPlayer(stream)
	if err != nil {
		log.Printf("audio player: %v", err)
		return
	}
	player.Play()
}
