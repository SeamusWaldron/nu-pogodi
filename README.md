# Nu, Pogodi! — Go Replication

A faithful Go replication of the Elektronika ИМ-02 "Nu, Pogodi!" Soviet LCD handheld game (1984), referencing the [Hanka8/Nu-pogodi](https://github.com/Hanka8/Nu-pogodi) JavaScript recreation.

The original is a Soviet clone of Nintendo's Game & Watch "Egg" (1981).

## Status

**Pre-development.** Analysis and planning complete.

## Architecture

- **LCD segment simulation** — fixed positions, on/off visibility (not pixel rendering)
- **Headless engine** with Step/Reset API for AI training
- **Ebitengine** wrapper with device casing background
- **oto** audio for beeper tones

## Documentation

- `docs/nu-pogodi-initial-analysis.md` — Game mechanics, LCD segment system, cultural context
- `docs/implementation-plan.md` — 4-phase plan with LCD rendering approach
- `docs/lessons-from-manic-miner.md` — Lessons from prior projects

## Credits

- **Original game:** Elektronika ИМ-02 (1984, USSR), clone of Nintendo Game & Watch "Egg" by Gunpei Yokoi
- **JavaScript reference:** Hanka8
- **Go implementation:** Seamus Waldron with Claude AI
