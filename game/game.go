// Package game implements the Ebitengine game loop for Nu Pogodi.
package game

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"

	"nu-pogodi/audio"
	"nu-pogodi/engine"
	"nu-pogodi/internal/assets"
)

// The casing image is 1560x1008. The CSS base is 520x337 at multiplier 1.0,
// so the casing is at 3x. All CSS pixel values × 3 = our coordinates.
const scale = 3.0

// Window dimensions (match casing image).
const (
	WindowW = 1560
	WindowH = 1008
)

// Game board (LCD screen area) position and size within the casing.
var (
	boardX = int(130 * scale)
	boardY = int(60 * scale)
	boardW = int(255 * scale) // 765
	boardH = int(189 * scale) // 567
)

// Wolf position on the LCD board (relative to board origin).
var wolfPositions = [4][2]float64{
	engine.WolfTopLeft:     {65 * scale, 80 * scale},
	engine.WolfTopRight:    {125 * scale, 80 * scale},
	engine.WolfBottomLeft:  {65 * scale, 80 * scale},
	engine.WolfBottomRight: {125 * scale, 80 * scale},
}

// Egg start positions on the LCD board.
var eggStartPositions = [4][2]float64{
	engine.RampTopLeft:     {24 * scale, 52 * scale},
	engine.RampTopRight:    {223 * scale, 52 * scale},
	engine.RampBottomLeft:  {24 * scale, 94 * scale},
	engine.RampBottomRight: {223 * scale, 94 * scale},
}

// Egg movement deltas per step.
var eggStepDelta = [4][2]float64{
	engine.RampTopLeft:     {9 * scale, 5 * scale},
	engine.RampTopRight:    {-9 * scale, 5 * scale},
	engine.RampBottomLeft:  {9 * scale, 5 * scale},
	engine.RampBottomRight: {-9 * scale, 5 * scale},
}

// Crashed egg positions.
var crashedEggPos = [4][2]float64{
	engine.RampTopLeft:     {49 * scale, 159 * scale},
	engine.RampTopRight:    {179 * scale, 159 * scale},
	engine.RampBottomLeft:  {49 * scale, 159 * scale},
	engine.RampBottomRight: {179 * scale, 159 * scale},
}

// Chicken running positions.
var chickenPos = [4][2]float64{
	engine.RampTopLeft:     {45 * scale, 147 * scale},
	engine.RampTopRight:    {193 * scale, 147 * scale},
	engine.RampBottomLeft:  {45 * scale, 147 * scale},
	engine.RampBottomRight: {193 * scale, 147 * scale},
}

// Score and lives positions.
var scorePos = [2]float64{142 * scale, 11 * scale}
var livesPos = [2]float64{126 * scale, 32 * scale}

var basicFace *text.GoXFace

func init() {
	basicFace = text.NewGoXFace(basicfont.Face7x13)
}

type Game struct {
	env *engine.GameEnv
}

func New() *Game {
	return &Game{
		env: engine.New(),
	}
}

func (g *Game) Update() error {
	switch g.env.State {
	case engine.StateTitle:
		g.updateTitle()
	case engine.StatePlaying:
		g.updatePlaying()
	case engine.StateGameOver:
		g.updateGameOver()
	}

	// Screenshot: Shift+8 (asterisk)
	if inpututil.IsKeyJustPressed(ebiten.Key8) &&
		(ebiten.IsKeyPressed(ebiten.KeyShift) || ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)) {
		g.takeScreenshot()
	}

	return nil
}

func (g *Game) updateTitle() {
	if inpututil.IsKeyJustPressed(ebiten.KeyA) {
		g.env.StartGame(engine.ModeA)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyB) {
		g.env.StartGame(engine.ModeB)
	}
}

func (g *Game) updatePlaying() {
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.env.SetWolfLeft(true)
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.env.SetWolfLeft(false)
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		g.env.SetWolfUp(true)
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		g.env.SetWolfUp(false)
	}

	oldScore := g.env.Score
	oldMisses := g.env.Misses

	g.env.Tick()

	if g.env.Score > oldScore {
		audio.PlayCollect()
	}
	if g.env.Misses > oldMisses {
		audio.PlayLifeDown()
	}
	if g.env.State == engine.StateGameOver {
		audio.PlayGameOver()
	}
}

func (g *Game) updateGameOver() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyA) || inpututil.IsKeyJustPressed(ebiten.KeyB) {
		g.env.State = engine.StateTitle
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)

	// Device casing
	screen.DrawImage(assets.Casing, nil)

	// LCD background
	lcdOp := &ebiten.DrawImageOptions{}
	bgBounds := assets.LCDBg.Bounds()
	lcdOp.GeoM.Scale(float64(boardW)/float64(bgBounds.Dx()), float64(boardH)/float64(bgBounds.Dy()))
	lcdOp.GeoM.Translate(float64(boardX), float64(boardY))
	lcdOp.ColorScale.Scale(0.71, 0.75, 0.70, 1.0)
	screen.DrawImage(assets.LCDBg, lcdOp)

	switch g.env.State {
	case engine.StateTitle:
		g.drawTitle(screen)
	case engine.StatePlaying:
		g.drawPlaying(screen)
	case engine.StateGameOver:
		g.drawPlaying(screen)
		g.drawGameOver(screen)
	}
}

func (g *Game) drawTitle(screen *ebiten.Image) {
	op := &text.DrawOptions{}
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(float64(boardX)+240, float64(boardY)+240)
	op.ColorScale.Scale(0.2, 0.2, 0.2, 1.0)
	text.Draw(screen, "PRESS A OR B", basicFace, op)
}

func (g *Game) drawPlaying(screen *ebiten.Image) {
	// Wolf
	wolfImg := g.wolfImage()
	wop := &ebiten.DrawImageOptions{}
	wx, wy := wolfPositions[g.env.WolfPos][0], wolfPositions[g.env.WolfPos][1]
	wop.GeoM.Translate(float64(boardX)+wx, float64(boardY)+wy)
	screen.DrawImage(wolfImg, wop)

	// Eggs
	for _, egg := range g.env.Eggs {
		eop := &ebiten.DrawImageOptions{}
		sx, sy := eggStartPositions[egg.Ramp][0], eggStartPositions[egg.Ramp][1]
		dx, dy := eggStepDelta[egg.Ramp][0], eggStepDelta[egg.Ramp][1]
		ex := sx + dx*float64(egg.Position)
		ey := sy + dy*float64(egg.Position)
		eop.GeoM.Scale(scale, scale)
		eop.GeoM.Translate(float64(boardX)+ex, float64(boardY)+ey)
		screen.DrawImage(assets.Egg, eop)
	}

	// Broken egg
	if g.env.BrokenEggRamp >= 0 {
		cop := &ebiten.DrawImageOptions{}
		cx, cy := crashedEggPos[g.env.BrokenEggRamp][0], crashedEggPos[g.env.BrokenEggRamp][1]
		cop.GeoM.Scale(scale, scale)
		cop.GeoM.Translate(float64(boardX)+cx, float64(boardY)+cy)
		screen.DrawImage(assets.CrashedEgg, cop)
	}

	// Running chicken
	if g.env.ChickenRamp >= 0 && g.env.ChickenFrame < 4 {
		chop := &ebiten.DrawImageOptions{}
		chx, chy := chickenPos[g.env.ChickenRamp][0], chickenPos[g.env.ChickenRamp][1]
		offset := float64(g.env.ChickenFrame) * 10 * scale
		if g.env.ChickenRamp == engine.RampTopLeft || g.env.ChickenRamp == engine.RampBottomLeft {
			chx -= offset
		} else {
			chx += offset
		}
		chop.GeoM.Scale(scale, scale)
		if g.env.ChickenRamp == engine.RampTopRight || g.env.ChickenRamp == engine.RampBottomRight {
			bounds := assets.Chicken[g.env.ChickenFrame].Bounds()
			chop.GeoM.Scale(-1, 1)
			chop.GeoM.Translate(float64(bounds.Dx())*scale, 0)
		}
		chop.GeoM.Translate(float64(boardX)+chx, float64(boardY)+chy)
		screen.DrawImage(assets.Chicken[g.env.ChickenFrame], chop)
	}

	g.drawScore(screen)
	g.drawMisses(screen)
}

func (g *Game) drawScore(screen *ebiten.Image) {
	scoreStr := fmt.Sprintf("%04d", g.env.Score)
	op := &text.DrawOptions{}
	op.GeoM.Scale(2.5, 2.5)
	op.GeoM.Translate(float64(boardX)+scorePos[0], float64(boardY)+scorePos[1])
	op.ColorScale.Scale(0.15, 0.15, 0.15, 1.0)
	text.Draw(screen, scoreStr, basicFace, op)
}

func (g *Game) drawMisses(screen *ebiten.Image) {
	for i := 0; i < g.env.Misses; i++ {
		lop := &ebiten.DrawImageOptions{}
		lx := livesPos[0] + float64(i)*20*scale
		ly := livesPos[1]
		lop.GeoM.Scale(0.5*scale, 0.5*scale)
		lop.GeoM.Translate(float64(boardX)+lx, float64(boardY)+ly)
		screen.DrawImage(assets.Life, lop)
	}
}

func (g *Game) drawGameOver(screen *ebiten.Image) {
	overlay := ebiten.NewImage(boardW, boardH)
	overlay.Fill(color.RGBA{0, 0, 0, 160})
	oop := &ebiten.DrawImageOptions{}
	oop.GeoM.Translate(float64(boardX), float64(boardY))
	screen.DrawImage(overlay, oop)

	goOp := &text.DrawOptions{}
	goOp.GeoM.Scale(3, 3)
	goOp.GeoM.Translate(float64(boardX)+230, float64(boardY)+180)
	goOp.ColorScale.Scale(1, 0.2, 0.2, 1)
	text.Draw(screen, "GAME OVER", basicFace, goOp)

	scoreOp := &text.DrawOptions{}
	scoreOp.GeoM.Scale(2, 2)
	scoreOp.GeoM.Translate(float64(boardX)+260, float64(boardY)+280)
	scoreOp.ColorScale.Scale(1, 1, 1, 1)
	text.Draw(screen, fmt.Sprintf("SCORE: %d", g.env.Score), basicFace, scoreOp)

	pressOp := &text.DrawOptions{}
	pressOp.GeoM.Scale(1.5, 1.5)
	pressOp.GeoM.Translate(float64(boardX)+220, float64(boardY)+380)
	pressOp.ColorScale.Scale(0.7, 0.7, 0.7, 1)
	text.Draw(screen, "PRESS ENTER TO CONTINUE", basicFace, pressOp)
}

func (g *Game) wolfImage() *ebiten.Image {
	switch g.env.WolfPos {
	case engine.WolfTopLeft:
		return assets.WolfLU
	case engine.WolfTopRight:
		return assets.WolfRU
	case engine.WolfBottomLeft:
		return assets.WolfLD
	case engine.WolfBottomRight:
		return assets.WolfRD
	}
	return assets.WolfLU
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return WindowW, WindowH
}

func (g *Game) takeScreenshot() {
	img := ebiten.NewImage(WindowW, WindowH)
	g.Draw(img)

	state := "title"
	switch g.env.State {
	case engine.StatePlaying:
		state = "playing"
	case engine.StateGameOver:
		state = "gameover"
	}

	filename := fmt.Sprintf("screenshot_nupogodi_%s_score%d_%s.png",
		state, g.env.Score, time.Now().Format("20060102_150405"))

	f, err := os.Create(filename)
	if err != nil {
		fmt.Printf("screenshot error: %v\n", err)
		return
	}
	defer f.Close()

	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}

	if err := png.Encode(f, rgba); err != nil {
		fmt.Printf("screenshot error: %v\n", err)
		return
	}
	fmt.Printf("screenshot saved: %s\n", filename)
}

func (g *Game) drawDebug(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %.1f FPS: %.1f", ebiten.ActualTPS(), ebiten.ActualFPS()))
}
