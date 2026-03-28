# Nu, Pogodi! — Initial Analysis

## A Completely Different Kind of Game

This is NOT a computer game with assembly source code. It's a **Soviet LCD handheld electronic game** — the "Elektronika ИМ-02", a clone of Nintendo's Game & Watch "Egg" (EG-26, 1981).

### What Makes This Different

| Aspect | Computer Games (MM, Jetpac, etc.) | LCD Handheld (Nu, Pogodi!) |
|---|---|---|
| Display | Pixel-based raster display | **Fixed LCD segments** (on/off only) |
| Graphics | Programmable sprites/tiles | **Pre-printed artwork** with selectable segments |
| Animation | Smooth pixel movement | **Discrete positions** (4 egg positions per ramp) |
| Sound | Synthesised audio | **Simple beeper** tones |
| Source | Assembly language | **No CPU code** — logic circuit / basic microcontroller |
| Complexity | Hundreds of routines | **~50 lines of game logic** |
| Reference | Z80/6502/6510 disassembly | **JavaScript recreation** + photos of physical device |

## The Original Hardware

**Elektronika ИМ-02** (Электроника ИМ-02):
- Soviet handheld manufactured from 1984
- Clone of Nintendo Game & Watch "Egg" (1981)
- Fixed LCD display with pre-printed background artwork
- The wolf (from the cartoon "Nu, Pogodi!" — "Well, Just You Wait!") catches eggs rolling down ramps from chickens
- 4 control positions: left-up, left-down, right-up, right-down
- Simple beeper for sounds
- Battery powered, clock function built in

## Game Mechanics (from JavaScript reference)

### Core Gameplay
- 4 ramps: top-left, top-right, bottom-left, bottom-right
- Chickens at the top of each ramp lay eggs
- Eggs roll down in 4 discrete steps (LCD segment positions)
- The wolf moves between 4 positions to catch eggs in a basket
- Caught egg = +1 point
- Missed egg = broken egg + lose a life (chicken runs away)
- 3 misses = game over

### Controls
- **Left/Right**: Select side (left ramps or right ramps)
- **Up/Down**: Select ramp height (upper or lower)
- Combined: 4 discrete positions

### Difficulty Progression
- Every 10 points: eggs spawn faster and fall faster
- Every 100 points: temporary slowdown (relief)
- At 200, 500, 1000 points: all accumulated misses cleared
- **Game A**: Fast start (2000ms spawn, 1000ms speed), gradual ramp
- **Game B**: Slow start (4000ms spawn, 800ms speed), aggressive ramp

### Timing (Game A defaults)
| Parameter | Start | Min | Change per 10pts |
|---|---|---|---|
| Egg spawn frequency | 2000ms | 1000ms | -450ms |
| Egg fall speed | 1000ms | 500ms | -40ms |

## Available Assets

The reference repo includes high-quality SVG/PNG assets:
- **Device casing**: Photo of the real Elektronika ИМ-02 (gold/red Soviet handheld)
- **LCD background**: SVG of the screen artwork (ramps, chickens, vegetation)
- **Wolf**: 4 SVG sprites (left-up, left-down, right-up, right-down)
- **Egg**: SVG egg + broken egg
- **Chicken**: 4-frame running animation SVGs
- **Life indicator**: SVG miss icon
- **Sound effects**: MP3 files for collect, miss, game over

## Implementation Approach

This is a fundamentally different project from the assembly-based games. We have two options:

### Option A: Faithful LCD Simulation
Replicate the look and feel of the actual handheld device:
- Render the device casing as the window background
- LCD segments that turn on/off (not smooth animation)
- Stepped egg movement (4 discrete positions per ramp)
- Authentic beeper sounds
- The charm is in the LCD aesthetic

### Option B: Enhanced Recreation
Modern take on the same gameplay:
- Smooth animation
- Enhanced graphics (while keeping the spirit)
- Sound effects
- Same core mechanics

**Recommendation: Option A** — the whole point is the authenticity of the LCD handheld experience. The discrete segment positions, the pre-printed background, the limited wolf positions — these ARE the game.

## Rendering Approach for LCD Simulation

Unlike all previous projects (which render to a pixel buffer), this game should:
1. Display the device casing image as the background
2. Display the LCD background artwork
3. Overlay wolf sprites at one of 4 fixed positions
4. Overlay egg sprites at discrete positions along each ramp (4 steps each)
5. Show/hide broken egg and running chicken sprites
6. Display score as LCD-style digit segments
7. Display miss indicators

Each visual element is either **visible or not** — there's no pixel-level rendering. It's essentially a state machine with image overlays.

## Complexity Assessment

This is by far the **simplest** game mechanically:
- 4 positions for the wolf
- 4 ramps × 4 egg positions = 16 possible egg locations
- Simple timing-based difficulty
- No complex physics, no 3D, no scrolling, no tile maps

**Estimated effort: 0.2x Manic Miner** (a few hours). The visual polish (making it look like a real LCD handheld) will take longer than the game logic.

## Cultural Context

"Nu, Pogodi!" (Ну, погоди!) is a beloved Soviet/Russian animated series (1969-2006) featuring a wolf constantly trying (and failing) to catch a hare. The handheld game replaced the wolf-and-hare premise with the wolf catching eggs from chickens, matching the Nintendo Game & Watch "Egg" gameplay. These Elektronika handhelds were the most popular electronic games in the Soviet Union and are highly collectible today.
