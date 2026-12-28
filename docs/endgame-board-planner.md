# Endgame board planner

## Context
Before prestige the board is cleared step by step and filled with Legendaries. A mistake can strand the run. Planning it by hand in Google Slides is slow and error-prone. Goal: recreate those slides in the prestige planner and have the steps worked out automatically.

## Status
- [x] Board and Crate editor, saved with the plan (F5 tab). Skully is shown but cannot be edited.
- [ ] Planner
- [ ] Step viewer

## Future improvements
- Revisit the item colours in the terminal the tool is mainly used in, whose palette differs from the IDE's.
- Item picker as a modal window on top of the tab, instead of replacing the Crate and Skully column.

## Rules
- Merging happens only on the board (7 x 8, the maximum at game 1.82). Positions do not affect the plan.
- Stations are bought at L1 or max level only (usually L5; Soul Grinder, Meteor and Prism L2). Merging is deterministic.
- The Crate takes one cell and holds most stations and items, not creatures. Crated things must be taken out to be merged or fed. The Crate can be removed only once empty.
- A returned L1 station always goes to Skully (LIFO stack). Taking it out needs a free cell. Nothing is placed in Skully by hand, so a starting layout has it empty and only the planner fills it.
- A full board can deadlock. The planner must avoid and flag this.
- NecroMerger, Unstable Rift and a non-empty Store-O cannot be removed. Store-O always stays, as its contents carry over.
- Everything else not needed (golems, cages, cap stations, enemies etc.) is listed as a first "remove these" step, at no rune cost.
- Leftover lower-level stations are built up into needed Legendaries when there is room and it saves runes, otherwise removed.
- Legendary order is free, except Liches last (the last Grave cannot be removed). Preferred: clear crated stations (not Graves), then Gorgons, Harpies etc., then Soul Stalkers, then Liches.
- Building one L5 from L1s needs 5 free cells at peak. With fewer, buy L5 directly, and the returned L1 goes unused.

## Still to build
- Planner (`internal/calculator/board.go`, using `data.LegendaryRecipes` and `data.StationCosts`): total runes and anything impossible, shown before step 1.
- Step viewer: Left/Right through the steps, each showing board, Crate, Skully, runes, checklist and "Next action". Editing the starting layout discards the steps.
- Separate issue: `calculator.CalculateTotalRunes` assumes every returned L1 is reused and can underestimate.

## Testing the planner
The hand-made slides for the last run are a reference: 9000 to 3800 Death/Cosmic over the Soul Stalker phase, and 4730 to 310 Ice over the Lich phase.
