# Game Mechanics: Necromerger Prestige Planner

This document serves as a knowledge base for the game mechanics and planning logic.

## Overview

### Base gameplay facts
- the game is a merger type
- the goal of the game is to "feed The Devourer", which means dragging things to an entity in the middle of the screen
  - this gives The Devourer a certain amount of `Food`, which is used to level up The Devourer (with the Food requirements rising each level)
- user operates on a grid ("lair") of variable size (starts small, grows as The Devourer levels up - thresholds for lair space growth are pre-set)
- the user has 3 types of resources - `Mana`, `Slime` and `Darkness`
- the user can earn another types of resources called `Runes`, which are of different color/type - `Ice` (blue), `Poison` (green), `Blood` (red), `Moon` (yellow), `Death` (dark blue) and `Cosmic` (purple/pink)
- the user can buy `Stations` for runes (types and costs are pre-set)
  - these stations occupy lair space, and do one or more of the following:
    - increase the resource cap
    - can be tapped by the player to use resources to produce creatures ("minions") or items
- there are about 25 creatures in the game, majority of which have levels
  - stations produce items ("parts") that the player merges together to form either higher level parts, or minions
  - merging minions increases their level
  - player can feed almost anything to The Devourer, even parts give Food
  - minions can have multiple of characteristics:
    - they can produce resources (on a set timer, e.g. 10 Mana every 10 seconds)
    - they can be dragged onto enemies to damage/kill them
  - there are minions who are specialized at different things:
    - some are better for damage
    - some are better for resource generation
    - some are better for feeding The Devourer
    - some are completely special and have special effects/abilities (mid-game and later)
- merging certain types of creatures also help summon `Champions`
  - these are special NPCs with various amount of HP that need to be killed (or fed to the Devourer)
  - upon killing a Champion, it drops a `Chest` of certain type
  - this Chest can be then tapped by the player to produce `Rune Piles`
    - detailed info can be found in [CHESTS.md](./CHESTS.md)
- stations also have levels and can be merged to increase their level
  - higher level stations produce higher level parts but also have higher resource cost per tap
- The Devourer also has Cravings:
  - it picks a certain amount of minions it wants the player to feed it
  - when a player completes the Craving, they get a substantial amount of Food as reward
- to unlock new stations and to give player some game goals, there are `Feats`
  - these are like quests for the player to complete
  - they are divided into `Tiers` (e.g. Tier 22 Feats)
  - completing a Feat gives a preset reward
  - completing all Feats in a Tier completes the Tier and unlocks new stations
- to help the player make the game easier, the game introduces `Spells`
  - these are divided into `Spell Pages` which unlock at specific Devourer levels
  - there are 34 spells divided into 6 pages (last page is incomplete yet)
  - each spell has multiple levels with predefined specific Rune costs
  - when player buys a Spell for Runes, it's a passive effect that is in effect for the rest of the game

# Prestiging
- details to this game mechanic is in [PRESTIGE.md](./PRESTIGE.md)

## Game details

### Stations
- not all stations listed here are relevant to the tasks this app is designed for
  - if needed, they will be added later
- almost all stations have 5 levels (with exception of `Soul Grinder` which only has 2 levels)
  - this means that Level 5 = 2x Level 4 = 4x Level 3 = 8x Level 2 = 16x Level 1
- stations:
  - `Grave` - costs 20 Ice Runes
  - `Supply Cupboard` - costs 20 Poison Runes
  - `Foul Chicken` - costs 30 Ice Runes and 15 Poison Runes
  - `Altar` - costs 20 Blood Runes
  - `Lectern` - costs 50 Ice Runes and 20 Moon Runes
  - `Fridge` - costs 50 Poison Runes and 20 Moon Runes
  - `Portal` - costs 30 Blood Runes and 30 Death Runes
  - `Crashed Saucer` - costs 20 Cosmic Runes
  - `Soul Grinder` - costs 200 Death Runes and 200 Cosmic Runes
  - `Meteor` - costs 400 Moon Runes and 400 Cosmic Runes (L1), has 2 levels, drop table in [CHAMPIONS.md](./CHAMPIONS.md)

### Runelings
- a special minion that pays out extra runes when fed to The Devourer
- parts: `Debris` (L1, from the Meteor), `Rock` (2x Debris), `Rune Rock` (2x Rock); Runeling = 2x Rune Rock
- a summoned Runeling is neutral; feeding The Devourer any amount of runes sets the Runeling to that rune type
- further runes of the same type charge it by the amount fed (piles are 2 / 5 / 12 / 30), split equally between multiple Runelings
- the fed runes are consumed as usual
- once fully charged it can be fed to The Devourer and gives back as many runes as its cap: 90 Ice, 75 Poison, 60 Blood, 45 Moon, 30 Death, 15 Cosmic
- the chosen type can't be changed, except by caging the Runeling (since 1.82), which resets type and charge

### Legendaries
- here are again the individual legendaries and how they are created:
- legendaries:
  - `Group 1` "Lessers":
    - `Lich` - created by merging 2x Level 5 `Grave`, gives back 1x Level 1 `Grave` 
    - `Gorgon` - created by merging 2x Level 5 `Supply Cupboard`, gives back 1x Level 1 `Supply Cupboard`
    - `Harpy` - created by merging 2x Level 5 `Altar`, gives back 1x Level 1 `Altar`
  - `Group 2` "Greaters":
    - `Reaper` - created by merging 2x Level 5 `Lectern`, gives back 1x Level 1 `Lectern`
    - `Cyclops` - created by merging 2x Level 5 `Fridge`, gives back 1x Level 1 `Fridge`
    - `Archdemon` - created by merging 2x Level 5 `Portal`, gives back 1x Level 1 `Portal`
  - `Group 3` "Mutants":
    - `The Cursed` - created by merging `Lich` and `Reaper`, **doesn't give back anything**
    - `The Colossus` - created by merging `Gorgon` and `Cyclops`, **doesn't give back anything**
    - `The Infernal` - created by merging `Harpy` and `Archdemon`, **doesn't give back anything**
  - `Group 4` "Aliens":
    - `Robo Chicken` - created by merging 2x Level 5 `Foul Chicken`, **doesn't give back anything**
    - `Shield Bot` - created by merging 2x Level 5 `Crashed Saucer`, gives back 1x Level 1 `Crashed Saucer`
    - `Soul Grinder` - created by merging 2x Level 5 `Soul Grinder`, gives back 1x Level 1 `Soul Grinder`
- from this, you can deduce the individual cost of these legendaries

## Resource cap targets
- some Feats ask for a combined Mana + Slime + Darkness cap, with a larger threshold each time (the app offers 200k, 400k, 600k and 800k)
- the default split of roughly 69% / 17% / 14% comes from a community spreadsheet; it is not a game rule, but works well enough

## Champion farming
- some hacked Level 5 stations are less efficient than unhacked ones, which appears to be intended

## Version 1.82 additions (late game, not implemented in the app)
Taken from the community wiki (necromerger.wiki.gg) in December 2026, not checked in game.

- **Seasoning Experiment II** effect doubled (implemented)
- **Lvl 100-500:** Cravings now come every 50 levels, Devourer Food requirements scale faster every 50 levels, Runelings can go into the Cage, Meteor can go into the Crate
- **Totems** summon a Legendary you have already unlocked, up to its limit
    - `Lesser Totem` - Lich, Gorgon or Harpy
    - `Greater Totem` - Reaper, Cyclops or Archdemon
    - `Alien Totem` - Robo Chicken, Shield Bot or Soul Stalker
    - sources: Feat tasks, Gid the Good, the Shop, and The Merchant (Lesser Totem only)
- **Lvl 500+:** 8 new Feat tiers
    - `2D Printer` (after Tier 33 Feats) - 900 Poison + 900 Ice Runes
    - `Gravity Disruptor` (after Tier 36 Feats) - 200 Cosmic Runes; merged with a Level 2 Prism it makes a Floating Prism
- **Group 5 "Mother's" Legendaries** (`Singularity`, `Binary`, `Tercet`) unlocked through Feats, see [PRESTIGE.md](./PRESTIGE.md). Their Time Shard bonuses are implemented, their rune costs are not
