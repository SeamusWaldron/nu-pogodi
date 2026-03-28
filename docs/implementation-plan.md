# Nu, Pogodi! Go Implementation Plan

## Approach: Faithful LCD Handheld Simulation

Replicate the look and feel of the Elektronika ИМ-02 device. The screen uses fixed LCD segments — images are either visible or invisible, never smoothly animated. The charm is in the authentic LCD aesthetic.

## Technology Stack
- **Language:** Go
- **Graphics:** Ebitengine — image overlays at fixed positions (not pixel rendering)
- **Audio:** oto/v3 — simple beeper tones (not SID/complex synthesis)
- **Assets:** SVG→PNG conversion of the existing artwork from the reference repo
- **Persistence:** JSON config (~/.nu-pogodi/config.json)

## Package Structure

```
nu-pogodi/
├── main.go
├── Makefile
├── action/
│   └── action.go            # Action{Left, Right, Up, Down, GameA, GameB, Enter, Escape}
├── engine/
│   ├── engine.go            # Headless GameEnv (very simple state machine)
│   ├── observation.go       # Wolf position, egg positions, score, misses
│   ├── constants.go         # Timing parameters, positions
│   └── engine_test.go
├── lcd/
│   ├── display.go           # LCD segment state (each element on/off)
│   ├── positions.go         # Fixed screen positions for all elements
│   └── renderer.go          # Render LCD state → Ebitengine image overlays
├── audio/
│   └── audio.go             # Simple beeper (collect, miss, game over tones)
├── assets/
│   ├── embed.go             # go:embed for all PNG/SVG assets
│   ├── *.png / *.svg        # Device casing, LCD background, wolf, egg, chicken sprites
│   └── sounds/              # MP3/WAV sound effects
├── config/
│   └── config.go            # High scores, settings
├── input/
│   └── input.go             # Keyboard → Action (arrows = 4 wolf positions)
├── game/
│   ├── game.go              # Ebitengine wrapper
│   ├── title.go             # Title/menu (Game A or Game B)
│   ├── settings.go
│   └── help.go
└── docs/
```

## Game State Machine

```
            ┌─────────┐
            │  Title   │ ← Select Game A or B
            └────┬─────┘
                 │ Start
            ┌────▼─────┐
            │ Playing   │ ← Wolf catches eggs
            └────┬─────┘
                 │ 3 misses
            ┌────▼─────┐
            │ Game Over │ ← Show score, check high score
            └────┬─────┘
                 │
            ┌────▼─────┐
            │  Title    │
            └───────────┘
```

## Engine State

```go
type GameEnv struct {
    State        int       // Title, Playing, GameOver
    Mode         int       // GameA or GameB
    Score        int
    Misses       int       // 0-3 (3 = game over)
    WolfPos      int       // 0=TopLeft, 1=TopRight, 2=BottomLeft, 3=BottomRight

    // Each ramp has an egg at position 0-3 (0=top/chicken, 3=bottom/wolf), or -1 (no egg)
    Eggs         [4]int    // Position on each ramp (-1 to 3)
    EggActive    [4]bool   // Whether each ramp has an active egg

    // Timing
    EggFrequency int       // ms between new egg spawns
    EggSpeed     int       // ms per egg step
    SpawnTimer   int       // Frames until next spawn
    FallTimers   [4]int    // Frames until each egg steps

    // Animation state
    BrokenEgg    int       // Which ramp shows broken egg (-1 = none)
    ChickenRun   int       // Which ramp shows running chicken (-1 = none)
    AnimTimer    int       // Animation frame counter
}
```

## LCD Segment Mapping

The LCD display has these toggleable elements:

### Wolf (4 positions — exactly one visible at a time)
| ID | Position | Asset |
|---|---|---|
| wolf_TL | Top-left ramp | wolf_LeftUp.svg |
| wolf_BL | Bottom-left ramp | wolf_LeftDown.svg |
| wolf_TR | Top-right ramp | wolf_RightUp.svg |
| wolf_BR | Bottom-right ramp | wolf_RightDown.svg |

### Eggs (4 ramps × 4 positions = 16 segments)
Each ramp has 4 egg positions (rolling from chicken down to wolf):
| Ramp | Pos 0 (top) | Pos 1 | Pos 2 | Pos 3 (bottom) |
|---|---|---|---|---|
| Top-Left | egg_TL_0 | egg_TL_1 | egg_TL_2 | egg_TL_3 |
| Top-Right | egg_TR_0 | egg_TR_1 | egg_TR_2 | egg_TR_3 |
| Bottom-Left | egg_BL_0 | egg_BL_1 | egg_BL_2 | egg_BL_3 |
| Bottom-Right | egg_BR_0 | egg_BR_1 | egg_BR_2 | egg_BR_3 |

### Status
| ID | Description |
|---|---|
| miss_1, miss_2, miss_3 | Life/miss indicators |
| score_digits | LCD digit segments for score |
| broken_egg_X | Broken egg at ramp X |
| chicken_X | Running chicken at ramp X |

## Implementation Phases

### Phase 1: Display & Assets
- Load and display the device casing image
- Load LCD background artwork
- Position all elements at their fixed screen coordinates
- Display wolf at each of the 4 positions
- Display eggs at each of the 16 segment positions
- Score display (LCD-style digits)
- Screenshot support (Shift+8, descriptive filename)

### Phase 2: Core Gameplay
- Wolf movement (4 positions from arrow keys)
- Egg spawning (random ramp, timed)
- Egg falling (4 steps per ramp, timed)
- Catch detection (wolf position matches egg ramp at position 3)
- Miss detection (egg reaches position 3, wolf elsewhere)
- Score increment
- Miss tracking (3 = game over)

### Phase 3: Difficulty & Modes
- Game A timing parameters
- Game B timing parameters
- Difficulty progression (every 10 points)
- Slowdown at 100-point intervals
- Miss clear at 200, 500, 1000 points

### Phase 4: Polish
- Broken egg animation (show briefly on miss)
- Chicken running animation (4 frames on miss)
- Sound effects (collect, miss, game over)
- Title screen (Game A / Game B selection)
- Game over screen
- High scores
- Settings, help

## Controls

| Key | Action |
|---|---|
| Arrow Left + Up | Wolf to top-left |
| Arrow Left + Down | Wolf to bottom-left |
| Arrow Right + Up | Wolf to top-right |
| Arrow Right + Down | Wolf to bottom-right |
| A | Start Game A |
| B | Start Game B |
| Escape | Settings / back |
| Shift+8 | Screenshot |

## Visual Reference

The game should look like you're holding the actual Elektronika ИМ-02:
- Gold/red plastic casing fills the window
- LCD screen area shows the pre-printed background
- Wolf and eggs appear as dark LCD segments on the light background
- Score shown in LCD digit font
- Miss indicators as small icons

## Estimated Effort

**0.2x Manic Miner** — this is the simplest game in the collection. The game logic is ~50 lines. Most of the work is in asset positioning and the LCD aesthetic.
