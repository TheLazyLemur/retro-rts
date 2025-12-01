# Retro RTS - Design Document

## Overview

A GBA-style RTS with PICO-8 constraints. Designed for d-pad + 4 buttons.

## Constraints

| Constraint | Value |
|------------|-------|
| Resolution | 160x144 |
| Colors | 16 (PICO-8 palette) |
| Input | D-pad + A/B/L/R + Start/Select |
| Unit sprites | 8x8 pixels |
| Building sprites | 16x16 pixels |
| Map size | 640x288 (4x2 screens) |

## Color Palette

PICO-8 16-color palette. Key assignments:

| Index | Color | Usage |
|-------|-------|-------|
| 0 | Black | Bar backgrounds, overlays |
| 1 | Dark blue | Screen background, unselected UI |
| 2 | Dark purple | Map grid lines |
| 4 | Brown | Rally flag pole, resource patch border |
| 5 | Gray | Unselected borders, unaffordable items |
| 6 | Light gray | Direction hints, debug text |
| 7 | White | Selection outlines, selected items, text |
| 8 | Red | Team 1 units/buildings, low health, unaffordable cost |
| 9 | Orange | Medium health (25-50%), resource patch base |
| 10 | Yellow | Gold display, rally flag, costs, resource sparkles, harvester active |
| 11 | Green | Health bar (>50%), production progress, target lines |
| 12 | Blue | Team 2 units/buildings, jump grid highlight |

## Controls

### Keyboard Mapping (Development)

| GBA | Keyboard |
|-----|----------|
| D-pad | Arrow keys |
| A | Z |
| B | X |
| L | A |
| R | S |
| Select | Tab |
| Start | Enter (pigo8 system menu: Resume/Restart/Quit) |

### Control Scheme

| Input | Action |
|-------|--------|
| D-pad | Move cursor (2px/frame) |
| A tap | Point select unit at cursor |
| A hold + D-pad | Box select |
| B | Attack-move selected units / Set rally point (if building selected) |
| L tap | Cycle control groups (1 → 2 → All → 1) |
| L hold + A | Assign selected units to group 1 |
| L hold + B | Assign selected units to group 2 |
| R hold | Open context-sensitive radial menu |
| Select hold | Camera jump grid |
| Select hold + A | Save current view as bookmark to selected quadrant |
| Start | pigo8 system menu (Resume/Restart/Quit) |

### Design Principles

- **Tap = quick action, Hold = modified action**
- No mode switching — modifiers only while held
- Two control groups maximum
- Cursor snaps to nearby units (12px radius) for easier selection

## Camera

| Parameter | Value |
|-----------|-------|
| Screen size | 160x144 |
| Map size | 640x288 (4x2 screens) |
| Edge pan threshold | 16px from screen edge |
| Pan speed | 2px/frame |

Camera pans automatically when cursor approaches screen edge. Clamped to map bounds.

### Jump Grid

Hold Select to display a 2x2 quadrant overlay:

```
┌─────────────┬─────────────┐
│      1      │      2      │
│ (Up+Left)   │ (Up+Right)  │
├─────────────┼─────────────┤
│      3      │      4      │
│ (Down+Left) │ (Down+Right)│
└─────────────┴─────────────┘
```

- D-pad diagonals select quadrant directly
- Single directions default to nearest quadrant:
  - Up → top-left (1)
  - Down → bottom-left (3)
  - Left → top-left (1)
  - Right → top-right (2)
- Selected quadrant highlighted in blue (12) with white border (7)
- Release Select to jump camera to quadrant center
- Cursor recenters on new view after jump
- **A while holding Select** saves current view to selected quadrant (custom bookmark)
- Custom bookmarks shown with yellow `*` next to quadrant number
- Bookmarks override default quadrant positions

## Units

### Unit Types

| Type | Speed | Damage | Range | Health | Cost | Build Time |
|------|-------|--------|-------|--------|------|------------|
| Marine | 0.6 | 5 | 10 | 30 | 25g | 3s |
| Tank | 0.3 | 15 | 30 | 80 | 50g | 5s |
| Sniper | 0.5 | 8 | 40 | 20 | 35g | 4s |

### Attack Speed

| Type | Cooldown |
|------|----------|
| Marine | 1.0s |
| Tank | 1.5s |
| Sniper | 0.8s |

### Unit Sprites (8x8)

Base = team color, 1 = white detail (color 7):

```
Marine:
0 0 1 1 1 1 0 0
0 0 1 1 1 1 0 0
0 1 1 0 0 1 1 0
0 0 0 0 0 0 0 0
0 0 0 0 0 0 0 0
0 0 1 0 0 1 0 0
0 0 1 0 0 1 0 0
0 1 1 0 0 1 1 0

Tank:
1 1 1 1 1 1 1 1
0 0 0 1 1 0 0 0
0 0 0 1 1 0 0 0
0 0 0 0 0 0 0 0
0 0 0 0 0 0 0 0
0 0 0 0 0 0 0 0
1 0 1 0 0 1 0 1
1 1 1 1 1 1 1 1

Sniper:
0 1 0 0 0 0 1 0
0 0 1 0 0 1 0 0
0 0 0 1 1 0 0 0
0 0 1 1 1 1 0 0
0 0 0 0 0 0 0 0
0 0 1 0 0 1 0 0
0 0 1 0 0 1 0 0
0 1 1 0 0 1 1 0
```

### Health Bar

- Position: 3px above unit
- Size: 8px wide, 2px tall
- Background: black (0)
- Fill color by health %:
  - >50%: green (11)
  - 25-50%: orange (9)
  - <25%: red (8)

### Selection Indicator

White (7) rectangle outline, 1px outside unit bounds (so 10x10 total).

## Buildings

### Building Types

| Building | Cost | Produces | Size |
|----------|------|----------|------|
| Barracks | 150g | Marine | 16x16 |
| Factory | 250g | Tank | 16x16 |
| Range | 200g | Sniper | 16x16 |
| Harvester | 100g | +10g/s income | 16x16 |

### Building Sprites (16x16)

Base = team color, 1 = white detail (color 7):

```
Barracks (door in center, windows):
1 1 1 1 1 1 1 1 1 1 1 1 1 1 1 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 1 1 0 0 0 0 0 0 1 1 0 0 1
1 0 0 1 1 0 0 0 0 0 0 1 1 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 1 1 1 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 1 1 1 1 1 1 1 1 1 1 1 1 1 1 1

Factory (smokestacks, large door):
1 1 1 1 1 1 1 1 1 1 1 1 1 1 1 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 1 1 0 0 1 1 1 1 0 0 1 1 0 1
1 0 1 1 0 0 1 1 1 1 0 0 1 1 0 1
1 0 1 1 0 0 1 1 1 1 0 0 1 1 0 1
1 0 1 1 0 0 0 0 0 0 0 0 1 1 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 1 1 1 1 1 1 1 1 0 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 1 1 1 1 1 1 1 1 1 1 1 1 1 1 1

Range (target/bow shape):
1 1 1 1 1 1 1 1 1 1 1 1 1 1 1 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 1 0 0 0 0 0 0 0 0 1 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 0 0 0 0 1 0 0 0 0 1 0 0 0 0 1
1 0 0 0 0 0 1 1 1 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 0 0 1 0 0 0 0 0 1
1 0 0 0 0 0 1 1 1 1 0 0 0 0 0 1
1 0 0 0 0 1 0 0 0 0 1 0 0 0 0 1
1 0 0 0 1 0 0 0 0 0 0 1 0 0 0 1
1 0 0 1 0 0 0 0 0 0 0 0 1 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 1 1 1 1 1 1 1 1 1 1 1 1 1 1 1

Harvester (circular/dome shape):
0 0 0 0 1 1 1 1 1 1 1 1 0 0 0 0
0 0 0 1 0 0 0 0 0 0 0 0 1 0 0 0
0 0 1 0 0 0 0 0 0 0 0 0 0 1 0 0
0 1 0 0 0 1 1 0 0 1 1 0 0 0 1 0
1 0 0 0 0 1 1 0 0 1 1 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
1 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
0 1 0 0 0 0 0 0 0 0 0 0 0 0 1 0
0 0 1 0 0 0 0 0 0 0 0 0 0 1 0 0
0 0 0 1 0 0 0 0 0 0 0 0 1 0 0 0
0 0 0 0 1 1 1 1 1 1 1 1 0 0 0 0
0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0
```

### Selection Indicator

White (7) rectangle outline, 1px outside building bounds (so 18x18 total).

### Production Bar

- Position: 2px below building (y + 18)
- Size: 16px wide, 3px tall
- Background: black (0)
- Fill: green (11)
- Border: white (7), 1px outside

### Rally Point

- Flag pole: brown (4), 1px wide, 7px tall
- Flag: yellow (10), 4x4 rectangle at top of pole
- Line from building center to rally: yellow (10)

### Unit Spawn Position

Units spawn at building position + (18, 4) — to the right of the building.

## Radial Menu

### Layout

- Background: dark blue (1), 80x60 rectangle centered on cursor
- Border: gray (5)
- Center crosshair: white (7), 3x3

### Item Positions (relative to center)

| Direction | Position offset | Index |
|-----------|-----------------|-------|
| Up | (-16, -24) | 0 |
| Right | (+12, -4) | 1 |
| Down | (-16, +16) | 2 |
| Left | (-38, -4) | 3 |

### Item Display

- Selected: white (7) background, black (0) text
- Affordable: white (7) text
- Unaffordable: gray (5) text
- Cost below label: yellow (10) if affordable, red (8) if not

### Direction Hints

Light gray (6) arrows at center: ^, >, v, <

### Context-Sensitive Menus

| Cursor Location | Menu Items |
|-----------------|------------|
| Empty space | Barracks (Up), Factory (Right), Harvester (Down), Range (Left) |
| Player Barracks | Marine (Up) |
| Player Factory | Tank (Up) |
| Player Range | Sniper (Up) |

## Combat

### Attack-Move Behavior

1. Unit moves toward target location
2. If enemy enters attack range, stop and engage
3. After enemy dies, continue to target location
4. Units auto-acquire nearest enemy when idle

### Damage Calculation

```
damage = attacker.Damage
target.Health -= damage
if target.Health <= 0: destroy target
```

No armor or damage types. Simple flat damage.

## Economy

### Starting Conditions

| Resource | Amount |
|----------|--------|
| Gold | 500g |

### Income

Harvester buildings generate +10g/second when within 32px of a resource patch center.

- Harvester checks distance from building center to patch center
- Yellow indicator appears above active harvesters
- Income ticks once per second

### Resource Patches

16x16 sprites marking harvestable locations.

**Visual:**
- Base: orange (9)
- Sparkles: yellow (10) scattered 3x3 squares
- Border: brown (4)

**Starting Locations:**

| Patch | Position | Notes |
|-------|----------|-------|
| 1 | (80, 100) | Near player base |
| 2 | (200, 60) | Player expansion |
| 3 | (320, 140) | Center |
| 4 | (440, 60) | Enemy expansion |
| 5 | (560, 100) | Near enemy base |
| 6 | (320, 240) | Bottom center |

### Gold Display

- Position: top-right corner (ScreenW - 50, 2)
- Color: yellow (10)
- Format: "Gold: {amount}"

## Match Setup

### Player Starting Units (left side)

| Unit | Position | Team |
|------|----------|------|
| Marine | (50, 60) | 1 |
| Marine | (70, 60) | 1 |
| Tank | (90, 60) | 1 |
| Sniper | (110, 60) | 1 |
| Sniper | (130, 60) | 1 |

### Player Starting Buildings (left side)

| Building | Position | Team |
|----------|----------|------|
| Barracks | (20, 80) | 1 |
| Factory | (20, 110) | 1 |

### Enemy Starting Units (right side)

| Unit | Position | Team |
|------|----------|------|
| Marine | (520, 100) | 2 |
| Marine | (540, 100) | 2 |
| Tank | (560, 100) | 2 |
| Sniper | (580, 100) | 2 |
| Sniper | (600, 100) | 2 |

## UI Layout

### HUD Elements

| Element | Position | Color |
|---------|----------|-------|
| Group indicator | (2, 2) | White (7) |
| Cursor position | (2, 10) | White (7) |
| Entity count | (2, 18) | Light gray (6) |
| Game data size | (2, 26) | Light gray (6) |
| Gold display | (ScreenW-50, 2) | Yellow (10) |
| Minimap | Bottom-right corner | Various |
| Debug messages | (2, ScreenH-8) bottom-up | Light gray (6) |

### Minimap

| Parameter | Value |
|-----------|-------|
| Size | 40x18 pixels (1:16 scale) |
| Position | Bottom-right (ScreenW-42, ScreenH-20) |
| Background | Black (0) |
| Border | Gray (5) |

**Minimap Elements:**
- Player units/buildings: Red (8) dots
- Enemy units/buildings: Blue (12) dots
- Resource patches: Yellow (10) dots
- Camera viewport: White (7) rectangle outline
- Buildings shown as 2x2 dots, units as 1x1

### Group Indicator Format

- "Grp: 1" — Group 1 selected
- "Grp: 2" — Group 2 selected
- "Grp: All" — All units selected
- "Grp: -" — No group

## Cursor

- Shape: crosshair with 3px arms and 3px center gap (9px total span)
- Color: white (7)
- Speed: 2px/frame
- Box select: white (7) rectangle outline from drag start to current position

## Game States

| State | Behavior |
|-------|----------|
| Playing | Normal gameplay |
| Paused | pigo8 built-in menu (Enter key) - Resume/Restart/Quit |
| Victory | Game frozen, "VICTORY!" overlay when all enemies dead |

## Win Condition

Destroy all enemy units. Victory overlay displayed when no enemies remain.

## References

- **8-Bit Armies/Hordes** — Simplified C&C, console controls
- **Halo Wars** — D-pad groups, radial menus, paint-select
- **C&C3 Kane's Wrath** — Radial interface for console
- **Advance Wars** — Turn-based but great GBA UX
- **Pikmin** — Direct control + army management
