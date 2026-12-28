# Endgame board planner

## Context
Before prestige the board is cleared step by step and filled with Legendaries. A mistake can strand the run. Planning it by hand in Google Slides is slow and error-prone. Goal: recreate those slides in the prestige planner and have the steps worked out automatically.

## Status
- [x] Board and Crate editor, saved with the plan (F5 tab). Skully is shown but cannot be edited.
- [x] Planner (`internal/calculator/board.go`)
- [x] Step viewer with done marks, saved with the plan

## Future improvements
- Revisit the item colours in the terminal the tool is mainly used in, whose palette differs from the IDE's.
- Item picker as a modal window on top of the tab, instead of replacing the Crate and Skully column.

## Rules
- Merging happens only on the board (7 x 8, the maximum at game 1.82). Positions do not affect the plan.
- Stations are bought at L1 or max level only (usually L5; Soul Grinder, Meteor and Prism L2). Merging is deterministic.
- The Crate takes one cell and holds most stations and items, not creatures. Crated things must be taken out to be merged or fed. The Crate can be removed only once empty.
- A returned L1 station always goes to Skully (LIFO stack). Taking it out needs a free cell. Nothing is placed in Skully by hand, so a starting layout has it empty and only the planner fills it.
- Skully holds at most 10 items (wiki). When a station type is finished, its unused returned stations are removed only if the room is needed later.
- A full board can deadlock. The planner must avoid and flag this.
- NecroMerger, Unstable Rift and a non-empty Store-O cannot be removed. Store-O always stays, as its contents carry over.
- Everything else not needed (golems, cages, cap stations, enemies etc.) is listed as a first "remove these" step, at no rune cost.
- Leftover lower-level stations are built up into needed Legendaries when there is room and it saves runes, otherwise removed.
- Legendary order is free, except Liches last (the last Grave cannot be removed). Preferred: clear crated stations (not Graves), then Gorgons, Harpies etc., then Soul Stalkers, then Liches.
- Building one L5 from L1s needs 5 free cells at peak. With fewer, buy L5 directly, and the returned L1 goes unused.

## How the planner works
- `g` generates the route, which is stored with the plan and does not change while it is followed. Changing the layout or the planned Legendaries only marks it as outdated.
- After clearing, a tidy-up step puts what stays at the top and what gets used up at the bottom. New Legendaries go to the first free cell, so the free area stays in one piece. Everything on the board can be moved, fixtures included.
- Every removal says why.
- One step per Legendary. Each is tried first reusing leftover and returned stations, then buying max level directly, then removing a leftover station for room.
- It is greedy: it does not search for a better order if it gets stuck.
- The route is first planned for the fewest runes. Shortcuts that save work are then taken, cheapest first and Soul Grinders last:
    - Buying max level while returned stations pile up in Skully, then using them all in one later rebuild. This costs nothing extra.
    - Skipping the last rebuild too, or removing leftover stations instead of building on them, paid for by runes that would be left over (by the Runes tab).
- A max-level station costs the same as the level 1 stations it is made of (16 x L1, or 2 x L1 for level 2 stations).
- Owned Legendaries are the higher of the "Have" column and what is on the board.

## Assumptions to check
- Every owned Legendary is on the board and takes a cell.

## Still to do
- `calculator.CalculateTotalRunes` (Runes tab) assumes every returned L1 is reused, so it can differ from the route's total.
- Mother's Legendaries are not planned.

## Testing the planner
The hand-made slides for the last run are a reference: 9000 to 3800 Death/Cosmic over the Soul Stalker phase, and 4730 to 310 Ice over the Lich phase.
