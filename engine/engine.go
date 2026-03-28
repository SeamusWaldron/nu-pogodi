// Package engine implements the headless Nu Pogodi game state machine.
package engine

import "math/rand"

// Game states.
const (
	StateTitle    = iota
	StatePlaying
	StateGameOver
)

// Wolf positions.
const (
	WolfTopLeft     = iota // 0
	WolfTopRight           // 1
	WolfBottomLeft         // 2
	WolfBottomRight        // 3
)

// Ramp indices (same as wolf positions).
const (
	RampTopLeft     = 0
	RampTopRight    = 1
	RampBottomLeft  = 2
	RampBottomRight = 3
)

// Game modes.
const (
	ModeA = iota
	ModeB
)

// Timing constants (in ticks at 60 TPS).
const TPS = 60

// Egg holds state for one egg on a ramp.
type Egg struct {
	Ramp     int // 0-3
	Position int // 0-3 (0=top near chicken, 3=bottom near wolf)
	Timer    int // ticks until next step
}

// GameEnv is the headless game state.
type GameEnv struct {
	State int
	Mode  int
	Score int
	Misses int

	WolfPos int

	Eggs       []*Egg
	SpawnTimer int

	// Timing parameters (in ticks)
	EggFrequency int // ticks between spawns
	EggSpeed     int // ticks per egg step

	// Animation state
	BrokenEggRamp int // -1 = none
	BrokenEggTimer int
	ChickenRamp   int // -1 = none
	ChickenFrame  int // 0-3
	ChickenTimer  int

	PrevRamp int // avoid consecutive same-ramp eggs

	// Difficulty tracking
	lastSpeedupScore int
}

func New() *GameEnv {
	return &GameEnv{
		State:          StateTitle,
		WolfPos:        WolfTopLeft,
		BrokenEggRamp:  -1,
		ChickenRamp:    -1,
		PrevRamp:       -1,
	}
}

func (g *GameEnv) StartGame(mode int) {
	g.State = StatePlaying
	g.Mode = mode
	g.Score = 0
	g.Misses = 0
	g.WolfPos = WolfTopLeft
	g.Eggs = nil
	g.BrokenEggRamp = -1
	g.ChickenRamp = -1
	g.PrevRamp = -1
	g.lastSpeedupScore = 0

	if mode == ModeA {
		g.EggFrequency = 2000 * TPS / 1000 // 120 ticks
		g.EggSpeed = 1000 * TPS / 1000     // 60 ticks
	} else {
		g.EggFrequency = 4000 * TPS / 1000 // 240 ticks
		g.EggSpeed = 800 * TPS / 1000      // 48 ticks
	}
	g.SpawnTimer = g.EggFrequency / 2 // first egg comes quicker
}

func (g *GameEnv) MoveWolf(pos int) {
	if g.State == StatePlaying {
		g.WolfPos = pos
	}
}

// SetWolfLeftRight sets horizontal position (true=left, false=right), preserving vertical.
func (g *GameEnv) SetWolfLeft(left bool) {
	if g.State != StatePlaying {
		return
	}
	if left {
		if g.WolfPos == WolfTopRight {
			g.WolfPos = WolfTopLeft
		} else if g.WolfPos == WolfBottomRight {
			g.WolfPos = WolfBottomLeft
		}
	} else {
		if g.WolfPos == WolfTopLeft {
			g.WolfPos = WolfTopRight
		} else if g.WolfPos == WolfBottomLeft {
			g.WolfPos = WolfBottomRight
		}
	}
}

func (g *GameEnv) SetWolfUp(up bool) {
	if g.State != StatePlaying {
		return
	}
	if up {
		if g.WolfPos == WolfBottomLeft {
			g.WolfPos = WolfTopLeft
		} else if g.WolfPos == WolfBottomRight {
			g.WolfPos = WolfTopRight
		}
	} else {
		if g.WolfPos == WolfTopLeft {
			g.WolfPos = WolfBottomLeft
		} else if g.WolfPos == WolfTopRight {
			g.WolfPos = WolfBottomRight
		}
	}
}

func (g *GameEnv) Tick() {
	if g.State != StatePlaying {
		return
	}

	// Update animations
	g.updateAnimations()

	// Spawn eggs
	g.SpawnTimer--
	if g.SpawnTimer <= 0 {
		g.spawnEgg()
		g.SpawnTimer = g.EggFrequency
	}

	// Move eggs
	g.updateEggs()

	// Difficulty progression
	g.updateDifficulty()
}

func (g *GameEnv) spawnEgg() {
	ramp := rand.Intn(4)
	// Avoid same ramp as last egg
	for ramp == g.PrevRamp {
		ramp = rand.Intn(4)
	}
	g.PrevRamp = ramp
	g.Eggs = append(g.Eggs, &Egg{
		Ramp:     ramp,
		Position: 0,
		Timer:    g.EggSpeed,
	})
}

func (g *GameEnv) updateEggs() {
	var remaining []*Egg
	for _, egg := range g.Eggs {
		egg.Timer--
		if egg.Timer <= 0 {
			egg.Position++
			egg.Timer = g.EggSpeed
			if egg.Position > 3 {
				// Egg reached the bottom — check catch
				if g.WolfPos == egg.Ramp {
					g.Score++
				} else {
					g.miss(egg.Ramp)
				}
				continue // remove this egg
			}
		}
		remaining = append(remaining, egg)
	}
	g.Eggs = remaining
}

func (g *GameEnv) miss(ramp int) {
	g.Misses++
	g.BrokenEggRamp = ramp
	g.BrokenEggTimer = TPS // show for 1 second
	g.ChickenRamp = ramp
	g.ChickenFrame = 0
	g.ChickenTimer = TPS * 2 // 2 seconds total

	if g.Misses >= 3 {
		g.State = StateGameOver
	}
}

func (g *GameEnv) updateAnimations() {
	if g.BrokenEggTimer > 0 {
		g.BrokenEggTimer--
		if g.BrokenEggTimer <= 0 {
			g.BrokenEggRamp = -1
		}
	}
	if g.ChickenTimer > 0 {
		g.ChickenTimer--
		// 4 frames over 2 seconds
		elapsed := TPS*2 - g.ChickenTimer
		g.ChickenFrame = elapsed / (TPS / 2)
		if g.ChickenFrame > 3 {
			g.ChickenFrame = 3
		}
		if g.ChickenTimer <= 0 {
			g.ChickenRamp = -1
		}
	}
}

func (g *GameEnv) updateDifficulty() {
	// Slow down at every 100 points
	if g.Score > 0 && g.Score%100 == 0 && g.Score != g.lastSpeedupScore {
		if g.Mode == ModeA {
			g.EggFrequency = 4000 * TPS / 1000
		} else {
			g.EggFrequency = 4000 * TPS / 1000
		}
	}

	// Clear misses at milestones
	if g.Score == 200 || g.Score == 500 || g.Score == 1000 {
		g.Misses = 0
	}

	// Speed up every 10 points
	tens := g.Score / 10
	lastTens := g.lastSpeedupScore / 10
	if tens > lastTens {
		minFreq := 60 * TPS / 1000 // ~60ms minimum
		minSpeed := 30 * TPS / 1000 // ~30ms minimum
		if minFreq < 4 {
			minFreq = 4
		}
		if minSpeed < 2 {
			minSpeed = 2
		}

		if g.EggFrequency > minFreq {
			if g.Mode == ModeA {
				g.EggFrequency -= 450 * TPS / 1000
			} else {
				g.EggFrequency -= 800 * TPS / 1000
			}
			if g.EggFrequency < minFreq {
				g.EggFrequency = minFreq
			}
		}
		if g.EggSpeed > minSpeed {
			if g.Mode == ModeA {
				g.EggSpeed -= 40 * TPS / 1000
			} else {
				g.EggSpeed -= 80 * TPS / 1000
			}
			if g.EggSpeed < minSpeed {
				g.EggSpeed = minSpeed
			}
		}
		g.lastSpeedupScore = g.Score
	}
}
