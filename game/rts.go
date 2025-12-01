package game

import (
	p8 "github.com/drpaneas/pigo8"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"

	"retro/components"
	"retro/debug"
	"retro/input"
)

const (
	MapWidth  = 640 // 4 screens wide
	MapHeight = 288 // 2 screens tall
)

type GameState int

const (
	StatePlaying GameState = iota
	StateVictory
)

type RtsGame struct {
	World          donburi.World
	unitQuery      *donburi.Query
	selectQuery    *donburi.Query
	buildingQuery  *donburi.Query
	resourceQuery  *donburi.Query

	Input     *input.State
	Cursor    *Cursor
	Camera    *Camera
	Selection *Selection
	Menu      *RadialMenu

	Gold       int
	State      GameState
	frameCount int
}

func NewRtsGame() *RtsGame {
	return &RtsGame{
		Input:     &input.State{},
		Cursor:    NewCursor(80, 72),
		Camera:    NewCamera(MapWidth, MapHeight),
		Selection: NewSelection(),
		Menu:      NewRadialMenu(),
		Gold:      500,
	}
}

func (g *RtsGame) SelectQuery() *donburi.Query {
	return g.selectQuery
}

func (g *RtsGame) Init() {
	g.World = donburi.NewWorld()

	g.unitQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Unit,
		components.Target,
	))

	g.selectQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Selectable,
	))

	g.buildingQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Building,
		components.Selectable,
	))

	g.resourceQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Resource,
	))

	// Spawn resource patches (spread across 640x288 map)
	g.spawnResource(80, 100)   // Near player base
	g.spawnResource(200, 60)   // Player expansion
	g.spawnResource(320, 140)  // Center
	g.spawnResource(440, 60)   // Enemy expansion
	g.spawnResource(560, 100)  // Near enemy base
	g.spawnResource(320, 240)  // Bottom center

	// Spawn player buildings (team 1) - left side
	g.spawnBuilding(20, 80, 1, components.BuildingBarracks)
	g.spawnBuilding(20, 110, 1, components.BuildingFactory)

	// Spawn player units (team 1) - left side
	g.spawnUnit(50, 60, 1, components.UnitInfantry)
	g.spawnUnit(70, 60, 1, components.UnitInfantry)
	g.spawnUnit(90, 60, 1, components.UnitTank)
	g.spawnUnit(110, 60, 1, components.UnitArcher)
	g.spawnUnit(130, 60, 1, components.UnitArcher)

	// Enemy units (team 2) - right side
	g.spawnUnit(520, 100, 2, components.UnitInfantry)
	g.spawnUnit(540, 100, 2, components.UnitInfantry)
	g.spawnUnit(560, 100, 2, components.UnitTank)
	g.spawnUnit(580, 100, 2, components.UnitArcher)
	g.spawnUnit(600, 100, 2, components.UnitArcher)
}

func (g *RtsGame) spawnUnit(x, y float32, team int, unitType components.UnitType) donburi.Entity {
	entity := g.World.Create(
		components.Position,
		components.Selectable,
		components.Unit,
		components.Target,
	)
	entry := g.World.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Selectable.SetValue(entry, components.SelectableData{Selected: false})
	components.Target.SetValue(entry, components.TargetData{Active: false})

	// Stats based on unit type
	var speed, damage, atkRange, health, atkCooldown float32
	switch unitType {
	case components.UnitInfantry:
		speed, damage, atkRange, health, atkCooldown = 0.6, 5, 10, 30, 1.0
	case components.UnitTank:
		speed, damage, atkRange, health, atkCooldown = 0.3, 15, 30, 80, 1.5
	case components.UnitArcher:
		speed, damage, atkRange, health, atkCooldown = 0.5, 8, 40, 20, 0.8
	}

	components.Unit.SetValue(entry, components.UnitData{
		Team:           team,
		Type:           unitType,
		Speed:          speed,
		Damage:         damage,
		Range:          atkRange,
		Health:         health,
		MaxHealth:      health,
		AttackCooldown: atkCooldown,
	})

	return entity
}

func (g *RtsGame) spawnBuilding(x, y float32, team int, buildingType components.BuildingType) donburi.Entity {
	entity := g.World.Create(
		components.Position,
		components.Selectable,
		components.Building,
	)
	entry := g.World.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Selectable.SetValue(entry, components.SelectableData{Selected: false})

	var produceTime float32
	switch buildingType {
	case components.BuildingBarracks:
		produceTime = 3.0 // 3 seconds per infantry
	case components.BuildingFactory:
		produceTime = 5.0 // 5 seconds per tank
	case components.BuildingRange:
		produceTime = 4.0 // 4 seconds per archer
	}

	components.Building.SetValue(entry, components.BuildingData{
		Type:        buildingType,
		Team:        team,
		ProduceTime: produceTime,
	})

	return entity
}

func (g *RtsGame) spawnResource(x, y float32) donburi.Entity {
	entity := g.World.Create(
		components.Position,
		components.Resource,
	)
	entry := g.World.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Resource.SetValue(entry, components.ResourceData{Amount: 1000})

	return entity
}

func (g *RtsGame) Update() {
	g.Input.Update()

	// Handle pigo8 restart
	if p8.Restart {
		p8.Restart = false
		g.Gold = 500
		g.State = StatePlaying
		g.Init()
		debug.Log("Game restarted")
		return
	}

	// Block game updates if victory (pigo8 handles pause via Enter key)
	if g.State == StateVictory {
		return
	}

	// Camera jump grid (Select button)
	if g.Camera.JumpGridActive {
		g.Camera.UpdateJumpSelection(g.Input.Up, g.Input.Down, g.Input.Left, g.Input.Right)

		// A = save current view to selected quadrant
		if g.Input.APressed() && g.Camera.JumpSelection >= 0 {
			g.Camera.SaveBookmark(g.Camera.JumpSelection)
			debug.Log("Saved bookmark %d", g.Camera.JumpSelection+1)
			g.Camera.JumpGridActive = false
			g.Camera.JumpSelection = -1
			return
		}

		// Release Select = jump to quadrant
		if g.Input.SelectReleased() {
			g.Camera.CloseJumpGrid()
			// Center cursor on new view
			g.Cursor.X = g.Camera.X + ScreenW/2
			g.Cursor.Y = g.Camera.Y + ScreenH/2
		}
		return // Block all other input while jump grid is active
	}

	if g.Input.SelectPressed() {
		g.Camera.OpenJumpGrid()
		return
	}

	// Handle menu first (blocks other input when open)
	if g.Menu.Active {
		g.handleMenuInput()
	} else {
		// Cursor and camera
		g.Cursor.Update(g.Input, MapWidth, MapHeight, g.Camera.X, g.Camera.Y)
		g.Camera.Update(g.Cursor.X, g.Cursor.Y)

		// Selection logic
		g.handleSelection()

		// Open menu with R
		if g.Input.RHeld() && !g.Menu.Active {
			g.openContextMenu()
		}
	}

	// Building production
	g.updateProduction()

	// Harvester income
	g.updateIncome()

	// Combat
	g.updateCombat()
	g.removeDeadUnits()
	g.checkVictory()

	// Unit movement toward targets
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		unit := components.Unit.Get(entry)
		target := components.Target.Get(entry)

		if !target.Active {
			return
		}

		dx := target.X - pos.X
		dy := target.Y - pos.Y
		dist := dx*dx + dy*dy

		if dist < 4 {
			target.Active = false
			return
		}

		// Normalize and move
		speed := unit.Speed
		if dist > 0 {
			invDist := speed / sqrt(dist)
			pos.X += dx * invDist
			pos.Y += dy * invDist
		}
	})
}

func (g *RtsGame) handleSelection() {
	// Cycle groups: tap L (quick press+release without A/B)
	if g.Input.LTapped() {
		g.Selection.CycleGroup()
		g.Selection.SelectGroup(g.World, g.selectQuery)
		debug.Log("Cycle group -> %d", g.Selection.CurrentGroup)
	}

	// Assign to group 1: hold L + press A
	if g.Input.LHeld() && g.Input.APressed() {
		g.Selection.AssignToGroup1(g.World, g.selectQuery)
		debug.Log("Assigned %d units to group 1", len(g.Selection.Group1))
	}

	// Assign to group 2: hold L + press B
	if g.Input.LHeld() && g.Input.BPressed() {
		g.Selection.AssignToGroup2(g.World, g.selectQuery)
		debug.Log("Assigned %d units to group 2", len(g.Selection.Group2))
	}

	// Box select release
	if g.Cursor.BoxSelectReleased {
		x1, y1, x2, y2 := g.Cursor.GetBoxSelectBounds()
		if x2-x1 > 4 || y2-y1 > 4 {
			// Box select
			g.Selection.DeselectAll(g.World, g.selectQuery)
			count := g.Selection.SelectInBox(g.World, g.selectQuery, x1, y1, x2, y2)
			debug.Log("Box selected %d units", count)
		} else {
			// Point select
			g.Selection.DeselectAll(g.World, g.selectQuery)
			name := g.Selection.SelectAtPoint(g.World, g.selectQuery, g.Cursor.X, g.Cursor.Y)
			if name != "" {
				debug.Log("Selected %s", name)
			}
		}
	}

	// Attack-move or set rally: B
	if g.Input.BPressed() && !g.Input.LHeld() {
		// Check if a building is selected
		buildingSelected := false
		g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
			sel := components.Selectable.Get(entry)
			if sel.Selected {
				building := components.Building.Get(entry)
				building.RallyX = g.Cursor.X
				building.RallyY = g.Cursor.Y
				building.RallySet = true
				buildingSelected = true
				debug.Log("Rally point set at %.0f,%.0f", g.Cursor.X, g.Cursor.Y)
			}
		})

		if !buildingSelected {
			g.Selection.CommandSelectedTo(g.World, g.selectQuery, g.Cursor.X, g.Cursor.Y)
			debug.Log("Attack-move to %.0f,%.0f", g.Cursor.X, g.Cursor.Y)
		}
	}
}

func (g *RtsGame) openContextMenu() {
	screenX := int(g.Cursor.X - g.Camera.X)
	screenY := int(g.Cursor.Y - g.Camera.Y)

	// Check if cursor is over a building
	var foundBuilding *components.BuildingData
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		if foundBuilding != nil {
			return
		}
		pos := components.Position.Get(entry)
		building := components.Building.Get(entry)

		// Buildings are 16x16
		if g.Cursor.X >= pos.X && g.Cursor.X <= pos.X+16 &&
			g.Cursor.Y >= pos.Y && g.Cursor.Y <= pos.Y+16 &&
			building.Team == 1 { // Only player buildings
			foundBuilding = building
		}
	})

	if foundBuilding != nil {
		g.Menu.OpenUnitMenu(screenX, screenY, foundBuilding)
		debug.Log("Opened unit menu")
	} else {
		g.Menu.OpenBuildingMenu(screenX, screenY)
		debug.Log("Opened building menu")
	}
}

func (g *RtsGame) handleMenuInput() {
	// Update selection based on d-pad
	g.Menu.UpdateSelection(g.Input.Up, g.Input.Down, g.Input.Left, g.Input.Right)

	// Close menu when R released
	if !g.Input.RHeld() {
		item := g.Menu.GetSelectedItem()
		if item != nil && item.Cost <= g.Gold {
			if g.Menu.Type == MenuBuilding {
				// Place building at cursor
				g.Gold -= item.Cost
				g.spawnBuilding(g.Cursor.X, g.Cursor.Y, 1, item.BuildingType)
				debug.Log("Built %s for %dg", item.Label, item.Cost)
			} else if g.Menu.Type == MenuUnit && g.Menu.TargetBuilding != nil {
				// Queue unit production
				g.Gold -= item.Cost
				g.Menu.TargetBuilding.QueueCount++
				if !g.Menu.TargetBuilding.Producing {
					g.Menu.TargetBuilding.Producing = true
					g.Menu.TargetBuilding.ProduceType = item.UnitType
					g.Menu.TargetBuilding.ProduceTimer = 0
				}
				debug.Log("Queued %s (%d in queue)", item.Label, g.Menu.TargetBuilding.QueueCount)
			}
		}
		g.Menu.Close()
	}
}

func (g *RtsGame) updateProduction() {
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		building := components.Building.Get(entry)

		if !building.Producing || building.QueueCount <= 0 {
			return
		}

		// Progress production (60 FPS assumed)
		building.ProduceTimer += 1.0 / 60.0

		if building.ProduceTimer >= building.ProduceTime {
			// Spawn unit
			spawnX := pos.X + 18 // Spawn to the right of building
			spawnY := pos.Y + 4

			unitType := building.ProduceType
			g.spawnUnit(spawnX, spawnY, building.Team, unitType)

			// If rally set, command unit to move there
			if building.RallySet {
				// Find the just-spawned unit and set its target
				g.unitQuery.Each(g.World, func(uEntry *donburi.Entry) {
					uPos := components.Position.Get(uEntry)
					if uPos.X == spawnX && uPos.Y == spawnY {
						target := components.Target.Get(uEntry)
						target.X = building.RallyX
						target.Y = building.RallyY
						target.Active = true
					}
				})
			}

			debug.Log("Produced unit")

			// Decrease queue
			building.QueueCount--
			building.ProduceTimer = 0

			if building.QueueCount <= 0 {
				building.Producing = false
			}
		}
	})
}

const (
	HarvesterRange  float32 = 32 // Detection radius for resource patches
	IncomePerSecond int     = 10
)

func (g *RtsGame) updateIncome() {
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		building := components.Building.Get(entry)
		if building.Type != components.BuildingHarvester {
			return
		}
		if building.Team != 1 { // Only player harvesters
			return
		}

		pos := components.Position.Get(entry)
		buildingCenterX := pos.X + 8
		buildingCenterY := pos.Y + 8

		// Check if near a resource patch
		building.NearPatch = false
		g.resourceQuery.Each(g.World, func(rEntry *donburi.Entry) {
			if building.NearPatch {
				return
			}
			rPos := components.Position.Get(rEntry)
			// Resource patch center (assuming 16x16)
			patchCenterX := rPos.X + 8
			patchCenterY := rPos.Y + 8

			dx := buildingCenterX - patchCenterX
			dy := buildingCenterY - patchCenterY
			distSq := dx*dx + dy*dy

			if distSq <= HarvesterRange*HarvesterRange {
				building.NearPatch = true
			}
		})

		// Generate income if near patch
		if building.NearPatch {
			building.IncomeTimer += 1.0 / 60.0
			if building.IncomeTimer >= 1.0 {
				g.Gold += IncomePerSecond
				building.IncomeTimer = 0
				debug.Log("+%dg from harvester", IncomePerSecond)
			}
		}
	})
}

func (g *RtsGame) updateCombat() {
	const dt = 1.0 / 60.0

	// Player units attack enemies
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if unit.Team != 1 { // Only player units attack
			return
		}

		// Tick down attack timer
		if unit.AttackTimer > 0 {
			unit.AttackTimer -= dt
		}

		// Can't attack yet
		if unit.AttackTimer > 0 {
			return
		}

		pos := components.Position.Get(entry)
		unitCenterX := pos.X + 4
		unitCenterY := pos.Y + 4

		// Find nearest enemy in range
		var targetEntry *donburi.Entry
		var targetDistSq float32 = unit.Range * unit.Range

		g.unitQuery.Each(g.World, func(enemyEntry *donburi.Entry) {
			if targetEntry != nil {
				return
			}
			enemyUnit := components.Unit.Get(enemyEntry)
			if enemyUnit.Team == 1 { // Skip allies
				return
			}

			enemyPos := components.Position.Get(enemyEntry)
			enemyCenterX := enemyPos.X + 4
			enemyCenterY := enemyPos.Y + 4

			dx := unitCenterX - enemyCenterX
			dy := unitCenterY - enemyCenterY
			distSq := dx*dx + dy*dy

			if distSq <= targetDistSq {
				targetEntry = enemyEntry
				targetDistSq = distSq
			}
		})

		// Attack if target found
		if targetEntry != nil {
			targetUnit := components.Unit.Get(targetEntry)
			targetUnit.Health -= unit.Damage
			unit.AttackTimer = unit.AttackCooldown

			// Stop moving while attacking
			if entry.HasComponent(components.Target) {
				target := components.Target.Get(entry)
				target.Active = false
			}
		}
	})
}

func (g *RtsGame) removeDeadUnits() {
	var toRemove []donburi.Entity

	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if unit.Health <= 0 {
			toRemove = append(toRemove, entry.Entity())
		}
	})

	for _, entity := range toRemove {
		g.World.Remove(entity)
		debug.Log("Unit destroyed")
	}
}

func (g *RtsGame) checkVictory() {
	// Check if any enemy units remain
	enemyCount := 0
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if unit.Team != 1 {
			enemyCount++
		}
	})

	if enemyCount == 0 {
		g.State = StateVictory
		debug.Log("VICTORY!")
	}
}

func (g *RtsGame) Draw() {
	p8.Cls(1) // Dark blue background

	camX, camY := g.Camera.X, g.Camera.Y

	// Draw map grid (debug)
	p8.Color(2)
	for x := 0; x < MapWidth; x += 32 {
		sx := x - int(camX)
		p8.Line(sx, 0, sx, ScreenH)
	}
	for y := 0; y < MapHeight; y += 32 {
		sy := y - int(camY)
		p8.Line(0, sy, ScreenW, sy)
	}

	// Draw resource patches
	g.resourceQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		sx := int(pos.X - camX)
		sy := int(pos.Y - camY)

		// Skip if off screen
		if sx < -16 || sx > ScreenW+16 || sy < -16 || sy > ScreenH+16 {
			return
		}

		DrawResourcePatch(sx, sy)
	})

	// Draw buildings
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		sel := components.Selectable.Get(entry)
		building := components.Building.Get(entry)

		sx := int(pos.X - camX)
		sy := int(pos.Y - camY)

		// Skip if off screen
		if sx < -16 || sx > ScreenW+16 || sy < -16 || sy > ScreenH+16 {
			return
		}

		// Building color by team
		teamColor := 8 // Red = team 1
		if building.Team == 2 {
			teamColor = 12 // Blue = team 2
		}

		// Draw building sprite
		DrawBuilding(sx, sy, building.Type, teamColor)

		// Selection indicator
		if sel.Selected {
			p8.Color(7)
			p8.Rect(sx-1, sy-1, sx+16, sy+16)
		}

		// Production bar
		if building.Producing && building.ProduceTime > 0 {
			progress := building.ProduceTimer / building.ProduceTime
			DrawProductionBar(sx, sy+18, progress, 16)
		}

		// Harvester active indicator
		if building.Type == components.BuildingHarvester && building.NearPatch {
			DrawHarvesterActive(sx, sy)
		}

		// Rally flag
		if building.RallySet {
			rx := int(building.RallyX - camX)
			ry := int(building.RallyY - camY)
			DrawRallyFlag(rx, ry)
			// Dotted line to rally
			p8.Color(10)
			p8.Line(sx+8, sy+16, rx, ry)
		}
	})

	// Draw units
	g.selectQuery.Each(g.World, func(entry *donburi.Entry) {
		// Skip buildings (handled above)
		if !entry.HasComponent(components.Unit) {
			return
		}

		pos := components.Position.Get(entry)
		sel := components.Selectable.Get(entry)
		unit := components.Unit.Get(entry)

		sx := int(pos.X - camX)
		sy := int(pos.Y - camY)

		// Skip if off screen
		if sx < -8 || sx > ScreenW+8 || sy < -8 || sy > ScreenH+8 {
			return
		}

		// Unit color by team
		teamColor := 8 // Red = team 1
		if unit.Team == 2 {
			teamColor = 12 // Blue = team 2
		}

		// Draw unit sprite
		DrawUnit(sx, sy, unit.Type, teamColor)

		// Health bar above unit
		DrawHealthBar(sx, sy-3, unit.Health, unit.MaxHealth, 8)

		// Selection indicator
		if sel.Selected {
			p8.Color(7)
			p8.Rect(sx-1, sy-1, sx+8, sy+8)
		}

		// Draw target line
		if entry.HasComponent(components.Target) {
			target := components.Target.Get(entry)
			if target.Active {
				p8.Color(11)
				tx := int(target.X - camX)
				ty := int(target.Y - camY)
				p8.Line(sx+4, sy+4, tx, ty)
			}
		}
	})

	// Draw cursor
	g.Cursor.Draw(camX, camY)

	// UI: current group
	p8.Color(7)
	groupText := "Grp: -"
	switch g.Selection.CurrentGroup {
	case Group1:
		groupText = "Grp: 1"
	case Group2:
		groupText = "Grp: 2"
	case GroupAll:
		groupText = "Grp: All"
	}
	p8.Print(groupText, 2, 2)

	// Cursor position
	p8.Print("Cur: "+itoa(int(g.Cursor.X))+","+itoa(int(g.Cursor.Y)), 2, 10)

	// Entity count and estimated game data
	unitCount := 0
	buildingCount := 0
	resourceCount := 0
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) { unitCount++ })
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) { buildingCount++ })
	g.resourceQuery.Each(g.World, func(entry *donburi.Entry) { resourceCount++ })

	// Estimated bytes: Unit ~60B, Building ~50B, Resource ~12B + ECS overhead ~100B/entity
	gameBytes := unitCount*160 + buildingCount*150 + resourceCount*112
	p8.Color(6)
	p8.Print("Ent: "+itoa(unitCount+buildingCount+resourceCount), 2, 18)
	p8.Print("~"+itoa(gameBytes)+"B", 2, 26)

	if g.frameCount%300 == 0 { // Log every 5 seconds
		debug.Log("Entities: %d units, %d buildings, %d resources = ~%d bytes",
			unitCount, buildingCount, resourceCount, gameBytes)
	}
	g.frameCount++

	// Gold display
	p8.Color(10)
	p8.Print("Gold: "+itoa(g.Gold), ScreenW-50, 2)

	// Minimap
	var minimapDots []MinimapDot

	// Add resources (yellow)
	g.resourceQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		minimapDots = append(minimapDots, MinimapDot{X: pos.X + 8, Y: pos.Y + 8, Color: 10, Size: 1})
	})

	// Add buildings
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		building := components.Building.Get(entry)
		color := 8 // Red for player
		if building.Team == 2 {
			color = 12 // Blue for enemy
		}
		minimapDots = append(minimapDots, MinimapDot{X: pos.X + 8, Y: pos.Y + 8, Color: color, Size: 2})
	})

	// Add units
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		unit := components.Unit.Get(entry)
		color := 8 // Red for player
		if unit.Team == 2 {
			color = 12 // Blue for enemy
		}
		minimapDots = append(minimapDots, MinimapDot{X: pos.X + 4, Y: pos.Y + 4, Color: color, Size: 1})
	})

	DrawMinimap(camX, camY, minimapDots)

	// Draw radial menu on top
	if g.Menu.Active {
		g.Menu.Draw(g.Gold)
	}

	// Draw jump grid overlay
	if g.Camera.JumpGridActive {
		DrawJumpGrid(g.Camera.JumpSelection, g.Camera.BookmarkSet)
	}

	// Game state overlays (pigo8 handles pause menu via Enter)
	if g.State == StateVictory {
		// Victory overlay
		p8.Color(0)
		p8.Rectfill(30, 50, 130, 90)
		p8.Color(10)
		p8.Rect(30, 50, 130, 90)
		p8.Print("VICTORY!", 55, 60)
		p8.Color(7)
		p8.Print("All enemies defeated", 32, 75)
	}

	// Debug messages
	msgs := debug.GetMessages()
	for i, msg := range msgs {
		p8.Color(6)
		p8.Print(msg, 2, ScreenH-8-(len(msgs)-1-i)*8)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

func sqrt(x float32) float32 {
	if x <= 0 {
		return 0
	}
	z := x / 2
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}
