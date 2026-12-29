# Changelog

Entries are grouped by the game version the data reflects.

## Game 1.82 (December 2026)

### Game data
- Doubled the Seasoning II experiment values.
- Added the "Mother's" Legendaries (Singularity, Binary, Tercet) to the prestige planner. Their rune costs are not included.
- Added the +100% Time Shard bonus for owning one of each Legendary in the other four groups.
- Renamed the Legendary groups to Lessers, Greaters, Mutants, Aliens and Mother's.
- Noted the rest of the 1.82 content in `mechanics/` (not implemented).

### App
- Station efficiency: added rune columns and extra chest taps per champion.
- Added the Meteor's price (400 Moon + 400 Cosmic).
- Prestige planner: new Endgame tab (F5) to lay out the board and Crate, saved with the plan.
- Endgame tab: `g` works out the steps to fill the board with the planned Legendaries, with written instructions and done marks. Spare runes are spent on saving work. See `docs/endgame-board-planner.md`.
- Station efficiency: takes hourly production per resource to show refill times and champions per hour.
- Esc returns to the main menu from every tool.
- Prestige planner: the plan menu (`x`) is drawn over the planner instead of replacing the screen.
- Clearer colours for the Ice, Poison, Blood, Death and Cosmic runes, and for Slime and Darkness.
- Station efficiency: now opens from the main menu, lists its keys, and says which caps to enter when there are no results.

### Fixes
- Drop chances of the unhacked Level 5 Lectern.
- Summary multipliers sometimes showing 1% too low because of rounding.
- A test that used an "Other" multiplier of 0.

## Game 1.79 (June - July 2026)

- Added the Firework skin (+2% all) to the resource cap calculator.
- Added the champion farming ("station efficiency") calculator.
- Fixed experiment costs and the repeated group bonus calculation.
- Rebuilt the app as a terminal UI with a prestige planner that can save and load plans, replacing the web API.

## Earlier (April 2026)

- First terminal UI: resource cap calculator.
