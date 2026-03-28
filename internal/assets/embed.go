// Package assets embeds all game assets.
package assets

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	//go:embed casing.png
	casingData []byte
	//go:embed lcd_bg.png
	lcdBgData []byte
	//go:embed wolf_lu.png
	wolfLUData []byte
	//go:embed wolf_ld.png
	wolfLDData []byte
	//go:embed wolf_ru.png
	wolfRUData []byte
	//go:embed wolf_rd.png
	wolfRDData []byte
	//go:embed egg.png
	eggData []byte
	//go:embed crashed_egg.png
	crashedEggData []byte
	//go:embed life.png
	lifeData []byte
	//go:embed chicken1.png
	chicken1Data []byte
	//go:embed chicken2.png
	chicken2Data []byte
	//go:embed chicken3.png
	chicken3Data []byte
	//go:embed chicken4.png
	chicken4Data []byte

	Casing     *ebiten.Image
	LCDBg      *ebiten.Image
	WolfLU     *ebiten.Image
	WolfLD     *ebiten.Image
	WolfRU     *ebiten.Image
	WolfRD     *ebiten.Image
	Egg        *ebiten.Image
	CrashedEgg *ebiten.Image
	Life       *ebiten.Image
	Chicken    [4]*ebiten.Image
)

func Init() {
	Casing = loadPNG(casingData)
	LCDBg = loadPNG(lcdBgData)
	WolfLU = loadPNG(wolfLUData)
	WolfLD = loadPNG(wolfLDData)
	WolfRU = loadPNG(wolfRUData)
	WolfRD = loadPNG(wolfRDData)
	Egg = loadPNG(eggData)
	CrashedEgg = loadPNG(crashedEggData)
	Life = loadPNG(lifeData)
	Chicken[0] = loadPNG(chicken1Data)
	Chicken[1] = loadPNG(chicken2Data)
	Chicken[2] = loadPNG(chicken3Data)
	Chicken[3] = loadPNG(chicken4Data)
}

func loadPNG(data []byte) *ebiten.Image {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatalf("decode png: %v", err)
	}
	return ebiten.NewImageFromImage(img)
}

// LoadSound returns raw bytes for audio files.
// Audio files are loaded from disk, not embedded (they're large MP3s).
func LoadImage(data []byte) image.Image {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatalf("decode png: %v", err)
	}
	return img
}
