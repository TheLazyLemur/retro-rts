package game

import (
	"sync"

	p8 "github.com/drpaneas/pigo8"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"

	"retro/components"
	"retro/fixed"
	"retro/game/netcmd"
	"retro/input"
)

const (
	MapWidth  = 640 // 4 screens wide
	MapHeight = 288 // 2 screens tall

	// Memory pool limits (GBA-style fixed allocation)
	MaxUnits       = 200
	MaxBuildings   = 50
	MaxResources   = 20
	MaxProjectiles = 100
	MaxEffects     = 50

	// Tank splash damage
	TankSplashRadius = 36 // Pixels from impact center
	TankSplashDamage = 32768 // 0.5 in Q16.16 (50% of direct damage to splash targets)

	// Spatial grid for O(1) neighbor lookup
	GridCellSize = 64 // Pixels per cell (should be >= max attack range)
	GridCols     = (MapWidth + GridCellSize - 1) / GridCellSize
	GridRows     = (MapHeight + GridCellSize - 1) / GridCellSize

	// Combat frame stagger - units search for targets on rotating frames
	CombatStaggerFrames = 3
)

// Explosion effect (visual only)
type Explosion struct {
	Active bool
	X, Y   float32
	Timer  int // Frames remaining
	Radius int // Current visual radius
}

type GameState int

const (
	StatePlaying GameState = iota
	StateVictory
)

type RtsGame struct {
	World           donburi.World
	unitQuery       *donburi.Query
	selectQuery     *donburi.Query
	buildingQuery   *donburi.Query
	resourceQuery   *donburi.Query
	projectileQuery *donburi.Query

	Input     *input.State
	Cursor    *Cursor
	Camera    *Camera
	Selection *Selection
	Menu      *RadialMenu

	Gold       map[int]int // Gold per team
	State      GameState
	frameCount int

	// Command queue for lockstep (processed in Update)
	cmdQueue   []netcmd.Command
	cmdQueueMu sync.Mutex

	// Network ID tracking
	nextNetId    int
	unitsByNetId map[int]*donburi.Entry

	// Pre-allocated buffers for zero-allocation hot paths
	selectedUnitIds []int                          // Reused for move commands
	minimapDots     [MaxUnits + MaxBuildings + MaxResources]MinimapDot // Fixed-size for minimap
	minimapDotCount int                            // Current count of active dots

	// Visual effects pool
	explosions [MaxEffects]Explosion

	// Spatial grid for combat (rebuilt each frame)
	unitGrid       [GridRows][GridCols][MaxUnits]*donburi.Entry
	unitGridCounts [GridRows][GridCols]int

	// Spatial grid for resources (rebuilt once at init, resources don't move)
	resourceGrid       [GridRows][GridCols][MaxResources]*donburi.Entry
	resourceGridCounts [GridRows][GridCols]int
	resourceGridBuilt  bool
}

func NewRtsGame() *RtsGame {
	return &RtsGame{
		Input:           &input.State{},
		Cursor:          NewCursor(80, 72),
		Camera:          NewCamera(MapWidth, MapHeight),
		Selection:       NewSelection(),
		Menu:            NewRadialMenu(),
		Gold:            map[int]int{1: 500, 2: 500}, // Both teams start with 500
		unitsByNetId:    make(map[int]*donburi.Entry),
		cmdQueue:        make([]netcmd.Command, 0, 256), // Pre-allocate command queue
		selectedUnitIds: make([]int, 0, MaxUnits),       // Pre-allocate selection buffer
	}
}

func (g *RtsGame) SelectQuery() *donburi.Query {
	return g.selectQuery
}

// QueueCommand adds a command to be processed in the next Update (thread-safe)
func (g *RtsGame) QueueCommand(cmd netcmd.Command) {
	g.cmdQueueMu.Lock()
	g.cmdQueue = append(g.cmdQueue, cmd)
	g.cmdQueueMu.Unlock()
}

func (g *RtsGame) processCommandQueue() {
	g.cmdQueueMu.Lock()
	cmds := g.cmdQueue
	g.cmdQueue = g.cmdQueue[:0] // Reset length, keep capacity
	g.cmdQueueMu.Unlock()

	for _, cmd := range cmds {
		g.ExecuteCommand(cmd)
	}
}

func (g *RtsGame) Init() {
	g.World = donburi.NewWorld()
	g.nextNetId = 0
	g.unitsByNetId = make(map[int]*donburi.Entry)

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

	g.projectileQuery = donburi.NewQuery(filter.Contains(
		components.Projectile,
	))

	// Pre-allocate entity pools (GBA-style fixed memory)
	g.initPools()

	// Spawn resource patches (spread across 640x288 map)
	g.spawnResource(fixed.FromInt(80), fixed.FromInt(100))   // Near player base
	g.spawnResource(fixed.FromInt(200), fixed.FromInt(60))   // Player expansion
	g.spawnResource(fixed.FromInt(320), fixed.FromInt(140))  // Center
	g.spawnResource(fixed.FromInt(440), fixed.FromInt(60))   // Enemy expansion
	g.spawnResource(fixed.FromInt(560), fixed.FromInt(100))  // Near enemy base
	g.spawnResource(fixed.FromInt(320), fixed.FromInt(240))  // Bottom center

	// Spawn team 1 buildings - left side
	g.spawnBuilding(fixed.FromInt(20), fixed.FromInt(80), 1, components.BuildingBarracks)
	g.spawnBuilding(fixed.FromInt(20), fixed.FromInt(110), 1, components.BuildingFactory)

	// Spawn team 1 units - left side
	g.spawnUnit(fixed.FromInt(50), fixed.FromInt(60), 1, components.UnitMarine)
	g.spawnUnit(fixed.FromInt(70), fixed.FromInt(60), 1, components.UnitMarine)
	g.spawnUnit(fixed.FromInt(90), fixed.FromInt(60), 1, components.UnitTank)
	g.spawnUnit(fixed.FromInt(110), fixed.FromInt(60), 1, components.UnitSniper)
	g.spawnUnit(fixed.FromInt(130), fixed.FromInt(60), 1, components.UnitSniper)

	// Spawn team 2 buildings - right side (mirrored)
	g.spawnBuilding(fixed.FromInt(604), fixed.FromInt(80), 2, components.BuildingBarracks)
	g.spawnBuilding(fixed.FromInt(604), fixed.FromInt(110), 2, components.BuildingFactory)

	// Spawn team 2 units - right side
	g.spawnUnit(fixed.FromInt(520), fixed.FromInt(60), 2, components.UnitMarine)
	g.spawnUnit(fixed.FromInt(540), fixed.FromInt(60), 2, components.UnitMarine)
	g.spawnUnit(fixed.FromInt(560), fixed.FromInt(60), 2, components.UnitTank)
	g.spawnUnit(fixed.FromInt(580), fixed.FromInt(60), 2, components.UnitSniper)
	g.spawnUnit(fixed.FromInt(600), fixed.FromInt(60), 2, components.UnitSniper)

	// Position camera and cursor based on local team
	localTeam := netcmd.GetLocalTeam()
	g.Camera.SetStartPosition(localTeam)
	g.Cursor.X = g.Camera.X + ScreenW/2
	g.Cursor.Y = g.Camera.Y + ScreenH/2
}

func (g *RtsGame) initPools() {
	// Pre-allocate unit pool
	for i := 0; i < MaxUnits; i++ {
		entity := g.World.Create(
			components.Position,
			components.Selectable,
			components.Unit,
			components.Target,
		)
		entry := g.World.Entry(entity)
		components.Unit.SetValue(entry, components.UnitData{Active: false})
	}

	// Pre-allocate building pool
	for i := 0; i < MaxBuildings; i++ {
		entity := g.World.Create(
			components.Position,
			components.Selectable,
			components.Building,
		)
		entry := g.World.Entry(entity)
		components.Building.SetValue(entry, components.BuildingData{Active: false})
	}

	// Pre-allocate resource pool
	for i := 0; i < MaxResources; i++ {
		entity := g.World.Create(
			components.Position,
			components.Resource,
		)
		entry := g.World.Entry(entity)
		components.Resource.SetValue(entry, components.ResourceData{Active: false})
	}

	// Pre-allocate projectile pool
	for i := 0; i < MaxProjectiles; i++ {
		entity := g.World.Create(
			components.Projectile,
		)
		entry := g.World.Entry(entity)
		components.Projectile.SetValue(entry, components.ProjectileData{Active: false})
	}
}

func (g *RtsGame) spawnUnit(x, y fixed.Fixed, team int, unitType components.UnitType) donburi.Entity {
	// Find inactive slot in pool
	var entry *donburi.Entry
	g.unitQuery.Each(g.World, func(e *donburi.Entry) {
		if entry != nil {
			return
		}
		unit := components.Unit.Get(e)
		if !unit.Active {
			entry = e
		}
	})

	if entry == nil {
		panic("unit pool exhausted!")
	}

	// Stats based on unit type (Q16.16 fixed-point)
	var speed, damage, atkRange, health, atkCooldown fixed.Fixed
	switch unitType {
	case components.UnitMarine:
		// 0.6, 5, 10, 30, 1.0
		speed = fixed.FromFloat(0.6)
		damage = fixed.FromInt(5)
		atkRange = fixed.FromInt(10)
		health = fixed.FromInt(30)
		atkCooldown = fixed.One
	case components.UnitTank:
		// 0.3, 15, 30, 80, 1.5
		speed = fixed.FromFloat(0.3)
		damage = fixed.FromInt(15)
		atkRange = fixed.FromInt(30)
		health = fixed.FromInt(80)
		atkCooldown = fixed.One.Add(fixed.Half)
	case components.UnitSniper:
		// 0.5, 8, 40, 20, 0.8
		speed = fixed.Half
		damage = fixed.FromInt(8)
		atkRange = fixed.FromInt(40)
		health = fixed.FromInt(20)
		atkCooldown = fixed.FromFloat(0.8)
	}

	// Assign network ID
	netId := g.nextNetId
	g.nextNetId++

	// Activate and configure
	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Selectable.SetValue(entry, components.SelectableData{Selected: false})
	components.Target.SetValue(entry, components.TargetData{Active: false})
	components.Unit.SetValue(entry, components.UnitData{
		Active:         true,
		NetId:          netId,
		Team:           team,
		Type:           unitType,
		Speed:          speed,
		Damage:         damage,
		Range:          atkRange,
		Health:         health,
		MaxHealth:      health,
		AttackCooldown: atkCooldown,
	})

	// Register in lookup map
	g.unitsByNetId[netId] = entry

	return entry.Entity()
}

func (g *RtsGame) spawnBuilding(x, y fixed.Fixed, team int, buildingType components.BuildingType) donburi.Entity {
	// Find inactive slot in pool
	var entry *donburi.Entry
	g.buildingQuery.Each(g.World, func(e *donburi.Entry) {
		if entry != nil {
			return
		}
		building := components.Building.Get(e)
		if !building.Active {
			entry = e
		}
	})

	if entry == nil {
		panic("building pool exhausted!")
	}

	var produceTime fixed.Fixed
	switch buildingType {
	case components.BuildingBarracks:
		produceTime = fixed.FromInt(3)
	case components.BuildingFactory:
		produceTime = fixed.FromInt(5)
	case components.BuildingRange:
		produceTime = fixed.FromInt(4)
	}

	// Activate and configure
	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Selectable.SetValue(entry, components.SelectableData{Selected: false})
	components.Building.SetValue(entry, components.BuildingData{
		Active:      true,
		Type:        buildingType,
		Team:        team,
		ProduceTime: produceTime,
	})

	return entry.Entity()
}

func (g *RtsGame) spawnResource(x, y fixed.Fixed) donburi.Entity {
	// Find inactive slot in pool
	var entry *donburi.Entry
	g.resourceQuery.Each(g.World, func(e *donburi.Entry) {
		if entry != nil {
			return
		}
		resource := components.Resource.Get(e)
		if !resource.Active {
			entry = e
		}
	})

	if entry == nil {
		panic("resource pool exhausted!")
	}

	// Activate and configure
	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Resource.SetValue(entry, components.ResourceData{Active: true, Amount: 1000})

	return entry.Entity()
}

func (g *RtsGame) spawnProjectile(fromX, fromY, toX, toY fixed.Fixed, targetNetId int, damage fixed.Fixed, team int, unitType components.UnitType) {
	// Find inactive slot in pool
	var entry *donburi.Entry
	g.projectileQuery.Each(g.World, func(e *donburi.Entry) {
		if entry != nil {
			return
		}
		proj := components.Projectile.Get(e)
		if !proj.Active {
			entry = e
		}
	})

	if entry == nil {
		return // Pool exhausted - drop projectile silently
	}

	// Calculate total distance for arc progress
	dx := toX.Sub(fromX)
	dy := toY.Sub(fromY)
	totalDist := fixed.Sqrt(dx.Mul(dx).Add(dy.Mul(dy)))

	// Speed varies by unit type
	var speed fixed.Fixed
	switch unitType {
	case components.UnitMarine:
		speed = fixed.FromInt(3) // Fast bullet
	case components.UnitTank:
		speed = fixed.One.Add(fixed.Half) // 1.5 - Slower lobbed shell
	case components.UnitSniper:
		speed = fixed.FromInt(5) // Very fast tracer
	default:
		speed = fixed.Two
	}

	// Activate and configure
	components.Projectile.SetValue(entry, components.ProjectileData{
		Active:      true,
		X:           fromX,
		Y:           fromY,
		Z:           fixed.Zero,
		TargetX:     toX,
		TargetY:     toY,
		TargetNetId: targetNetId,
		Damage:      damage,
		Speed:       speed,
		Team:        team,
		UnitType:    unitType,
		Progress:    fixed.Zero,
		TotalDist:   totalDist,
	})
}

func (g *RtsGame) Update() {
	g.Input.Update()
	g.processCommandQueue()

	// Handle pigo8 restart
	if p8.Restart {
		p8.Restart = false
		g.Gold = map[int]int{1: 500, 2: 500}
		g.State = StatePlaying
		g.Init()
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
		// Only snap when not actively moving cursor
		if !g.Input.Up && !g.Input.Down && !g.Input.Left && !g.Input.Right {
			g.snapCursorToUnit()
		}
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
	g.updateProjectiles()
	g.updateExplosions()
	g.removeDeadUnits()
	g.checkVictory()

	// Unit movement toward targets
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if !unit.Active {
			return
		}

		// Stop movement while engaging enemy
		if unit.Engaging {
			return
		}

		pos := components.Position.Get(entry)
		target := components.Target.Get(entry)

		if !target.Active {
			return
		}

		dx := target.X.Sub(pos.X)
		dy := target.Y.Sub(pos.Y)
		distSq := dx.Mul(dx).Add(dy.Mul(dy))

		// Within 2 pixels (4 in fixed squared = 4*65536*65536 but we compare raw)
		if distSq < fixed.FromInt(4) {
			target.Active = false
			return
		}

		// Normalize and move using inverse sqrt
		if distSq > fixed.Zero {
			invDist := fixed.InvSqrt(distSq)
			vx := dx.Mul(unit.Speed).Mul(invDist)
			vy := dy.Mul(unit.Speed).Mul(invDist)
			pos.X = pos.X.Add(vx)
			pos.Y = pos.Y.Add(vy)
		}
	})
}

func (g *RtsGame) handleSelection() {
	// === LOCAL-ONLY (UI/selection - no server roundtrip) ===

	// Cycle groups: tap L
	if g.Input.LTapped() {
		g.Selection.CycleGroup()
		g.Selection.SelectGroup(g.World, g.selectQuery)
	}

	// Assign to group 1: hold L + press A
	if g.Input.LHeld() && g.Input.APressed() {
		g.Selection.AssignToGroup1(g.World, g.selectQuery)
	}

	// Assign to group 2: hold L + press B
	if g.Input.LHeld() && g.Input.BPressed() {
		g.Selection.AssignToGroup2(g.World, g.selectQuery)
	}

	// Box/point select
	if g.Cursor.BoxSelectReleased {
		x1, y1, x2, y2 := g.Cursor.GetBoxSelectBounds()
		g.Selection.DeselectAll(g.World, g.selectQuery)
		if x2-x1 > 4 || y2-y1 > 4 {
			g.Selection.SelectInBox(g.World, g.selectQuery, x1, y1, x2, y2)
		} else {
			g.Selection.SelectAtPoint(g.World, g.selectQuery, g.Cursor.X, g.Cursor.Y)
		}
	}

	// === SERVER-AUTHORITATIVE (game state - lockstep) ===

	// Move or rally: B
	if g.Input.BPressed() && !g.Input.LHeld() {
		buildingSelected := false
		g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
			building := components.Building.Get(entry)
			if !building.Active {
				return
			}
			sel := components.Selectable.Get(entry)
			if sel.Selected {
				buildingSelected = true
			}
		})

		if buildingSelected {
			netcmd.Rally(g.Cursor.X, g.Cursor.Y)
		} else {
			// Capture selected unit IDs at command time
			unitIds := g.getSelectedUnitIds()
			if len(unitIds) > 0 {
				netcmd.Move(g.Cursor.X, g.Cursor.Y, unitIds)
			}
		}
	}
}

func (g *RtsGame) getSelectedUnitIds() []int {
	localTeam := netcmd.GetLocalTeam()
	g.selectedUnitIds = g.selectedUnitIds[:0] // Reset length, keep capacity
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if !unit.Active || unit.Team != localTeam {
			return
		}
		sel := components.Selectable.Get(entry)
		if sel.Selected {
			g.selectedUnitIds = append(g.selectedUnitIds, unit.NetId)
		}
	})
	return g.selectedUnitIds
}

// ExecuteCommand handles commands received from the server (lockstep)
func (g *RtsGame) ExecuteCommand(cmd netcmd.Command) {
	switch cmd.Type {
	case netcmd.CmdCycleGroup:
		g.Selection.CycleGroup()
		g.Selection.SelectGroup(g.World, g.selectQuery)

	case netcmd.CmdAssignGroup:
		group := int(cmd.Data["group"].(float64))
		if group == 1 {
			g.Selection.AssignToGroup1(g.World, g.selectQuery)
		} else {
			g.Selection.AssignToGroup2(g.World, g.selectQuery)
		}

	case netcmd.CmdSelectGroup:
		// Not used yet but here for completeness
		g.Selection.SelectGroup(g.World, g.selectQuery)

	case netcmd.CmdSelect:
		x := float32(cmd.Data["x"].(float64))
		y := float32(cmd.Data["y"].(float64))
		g.Selection.DeselectAll(g.World, g.selectQuery)
		g.Selection.SelectAtPoint(g.World, g.selectQuery, x, y)

	case netcmd.CmdBoxSelect:
		x1 := float32(cmd.Data["x1"].(float64))
		y1 := float32(cmd.Data["y1"].(float64))
		x2 := float32(cmd.Data["x2"].(float64))
		y2 := float32(cmd.Data["y2"].(float64))
		g.Selection.DeselectAll(g.World, g.selectQuery)
		g.Selection.SelectInBox(g.World, g.selectQuery, x1, y1, x2, y2)

	case netcmd.CmdMove:
		x := fixed.FromFloat(float32(cmd.Data["x"].(float64)))
		y := fixed.FromFloat(float32(cmd.Data["y"].(float64)))
		unitIdsRaw := cmd.Data["units"].([]any)
		for _, idRaw := range unitIdsRaw {
			netId := int(idRaw.(float64))
			entry, ok := g.unitsByNetId[netId]
			if ok && entry.Valid() && entry.HasComponent(components.Target) {
				target := components.Target.Get(entry)
				target.X = x
				target.Y = y
				target.Active = true
				// Mark move order frame for disengage grace period
				unit := components.Unit.Get(entry)
				unit.MoveOrderFrame = g.frameCount
			}
		}

	case netcmd.CmdRally:
		x := fixed.FromFloat(float32(cmd.Data["x"].(float64)))
		y := fixed.FromFloat(float32(cmd.Data["y"].(float64)))
		g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
			building := components.Building.Get(entry)
			if !building.Active {
				return
			}
			sel := components.Selectable.Get(entry)
			if sel.Selected {
				building.RallyX = x
				building.RallyY = y
				building.RallySet = true
			}
		})

	case netcmd.CmdBuild:
		team := int(cmd.Data["team"].(float64))
		cost := int(cmd.Data["cost"].(float64))
		if g.Gold[team] < cost {
			return // Not enough gold - reject command
		}
		g.Gold[team] -= cost
		x := fixed.FromFloat(float32(cmd.Data["x"].(float64)))
		y := fixed.FromFloat(float32(cmd.Data["y"].(float64)))
		buildingType := components.BuildingType(cmd.Data["building_type"].(float64))
		g.spawnBuilding(x, y, team, buildingType)

	case netcmd.CmdProduce:
		team := int(cmd.Data["team"].(float64))
		cost := int(cmd.Data["cost"].(float64))
		if g.Gold[team] < cost {
			return // Not enough gold - reject command
		}
		g.Gold[team] -= cost
		unitType := components.UnitType(cmd.Data["unit_type"].(float64))
		bx := fixed.FromFloat(float32(cmd.Data["bx"].(float64)))
		by := fixed.FromFloat(float32(cmd.Data["by"].(float64)))
		// Find building by position and queue production
		g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
			building := components.Building.Get(entry)
			if !building.Active || building.Team != team {
				return
			}
			pos := components.Position.Get(entry)
			if pos.X == bx && pos.Y == by {
				building.QueueCount++
				if !building.Producing {
					building.Producing = true
					building.ProduceType = unitType
					building.ProduceTimer = fixed.Zero
				}
			}
		})
	}
}

func (g *RtsGame) openContextMenu() {
	localTeam := netcmd.GetLocalTeam()
	screenX := int(g.Cursor.X - g.Camera.X)
	screenY := int(g.Cursor.Y - g.Camera.Y)

	// Check if cursor is over a building
	var foundBuilding *components.BuildingData
	var buildingX, buildingY float32
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		if foundBuilding != nil {
			return
		}
		building := components.Building.Get(entry)
		if !building.Active {
			return
		}
		pos := components.Position.Get(entry)
		posXf := pos.X.ToFloat()
		posYf := pos.Y.ToFloat()

		// Buildings are 16x16
		if g.Cursor.X >= posXf && g.Cursor.X <= posXf+16 &&
			g.Cursor.Y >= posYf && g.Cursor.Y <= posYf+16 &&
			building.Team == localTeam { // Only local team buildings
			foundBuilding = building
			buildingX = posXf
			buildingY = posYf
		}
	})

	if foundBuilding != nil {
		g.Menu.OpenUnitMenu(screenX, screenY, foundBuilding, buildingX, buildingY)
	} else {
		g.Menu.OpenBuildingMenu(screenX, screenY)
	}
}

func (g *RtsGame) handleMenuInput() {
	// Update selection based on d-pad
	g.Menu.UpdateSelection(g.Input.Up, g.Input.Down, g.Input.Left, g.Input.Right)

	// Close menu when R released
	if !g.Input.RHeld() {
		localTeam := netcmd.GetLocalTeam()
		item := g.Menu.GetSelectedItem()
		if item != nil && item.Cost <= g.Gold[localTeam] {
			if g.Menu.Type == MenuBuilding {
				// Send build command with cost (validated/deducted on execute)
				netcmd.Build(int(item.BuildingType), g.Cursor.X, g.Cursor.Y, item.Cost)
			} else if g.Menu.Type == MenuUnit && g.Menu.TargetBuilding != nil {
				// Send produce command with building position (validated/deducted on execute)
				netcmd.Produce(int(item.UnitType), item.Cost, g.Menu.TargetBuildingX, g.Menu.TargetBuildingY)
			}
		}
		g.Menu.Close()
	}
}

func (g *RtsGame) updateProduction() {
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		building := components.Building.Get(entry)
		if !building.Active {
			return
		}
		pos := components.Position.Get(entry)

		if !building.Producing || building.QueueCount <= 0 {
			return
		}

		// Progress production (60 FPS assumed)
		building.ProduceTimer = building.ProduceTimer.Add(DtFixed)

		if building.ProduceTimer.Gte(building.ProduceTime) {
			// Spawn unit
			spawnX := pos.X.Add(fixed.FromInt(18)) // Spawn to the right of building
			spawnY := pos.Y.Add(fixed.FromInt(4))

			unitType := building.ProduceType
			spawnedEntity := g.spawnUnit(spawnX, spawnY, building.Team, unitType)

			// If rally set, command unit to move there (use returned entity directly)
			if building.RallySet {
				spawnedEntry := g.World.Entry(spawnedEntity)
				target := components.Target.Get(spawnedEntry)
				target.X = building.RallyX
				target.Y = building.RallyY
				target.Active = true
			}

			// Decrease queue
			building.QueueCount--
			building.ProduceTimer = fixed.Zero

			if building.QueueCount <= 0 {
				building.Producing = false
			}
		}
	})
}

// Fixed-point constants for game logic
var (
	HarvesterRange  = fixed.FromInt(32) // Detection radius for resource patches
	IncomePerSecond = 10
	DtFixed         = fixed.One.DivInt(60) // 1/60 in fixed-point
)

func (g *RtsGame) buildResourceGrid() {
	if g.resourceGridBuilt {
		return
	}

	// Clear grid counts
	for row := range g.resourceGridCounts {
		for col := range g.resourceGridCounts[row] {
			g.resourceGridCounts[row][col] = 0
		}
	}

	// Populate grid with active resources
	g.resourceQuery.Each(g.World, func(entry *donburi.Entry) {
		resource := components.Resource.Get(entry)
		if !resource.Active {
			return
		}
		pos := components.Position.Get(entry)
		col := pos.X.ToInt() / GridCellSize
		row := pos.Y.ToInt() / GridCellSize

		// Clamp to grid bounds
		if col < 0 {
			col = 0
		} else if col >= GridCols {
			col = GridCols - 1
		}
		if row < 0 {
			row = 0
		} else if row >= GridRows {
			row = GridRows - 1
		}

		count := g.resourceGridCounts[row][col]
		if count < MaxResources {
			g.resourceGrid[row][col][count] = entry
			g.resourceGridCounts[row][col] = count + 1
		}
	})

	g.resourceGridBuilt = true
}

func (g *RtsGame) updateIncome() {
	// Build resource grid once (resources don't move)
	g.buildResourceGrid()

	rangeSq := HarvesterRange.Mul(HarvesterRange)
	searchRadius := HarvesterRange.ToInt()/GridCellSize + 1

	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		building := components.Building.Get(entry)
		if !building.Active || building.Type != components.BuildingHarvester {
			return
		}

		pos := components.Position.Get(entry)
		eight := fixed.FromInt(8)
		buildingCenterX := pos.X.Add(eight)
		buildingCenterY := pos.Y.Add(eight)

		// Check if near a resource patch using spatial grid
		building.NearPatch = false
		centerCol := pos.X.ToInt() / GridCellSize
		centerRow := pos.Y.ToInt() / GridCellSize

		// Check nearby cells only
		for row := centerRow - searchRadius; row <= centerRow+searchRadius && !building.NearPatch; row++ {
			if row < 0 || row >= GridRows {
				continue
			}
			for col := centerCol - searchRadius; col <= centerCol+searchRadius && !building.NearPatch; col++ {
				if col < 0 || col >= GridCols {
					continue
				}

				count := g.resourceGridCounts[row][col]
				for i := 0; i < count && !building.NearPatch; i++ {
					rEntry := g.resourceGrid[row][col][i]
					resource := components.Resource.Get(rEntry)
					if !resource.Active {
						continue
					}
					rPos := components.Position.Get(rEntry)
					dx := buildingCenterX.Sub(rPos.X.Add(eight))
					dy := buildingCenterY.Sub(rPos.Y.Add(eight))

					if dx.Mul(dx).Add(dy.Mul(dy)).Lte(rangeSq) {
						building.NearPatch = true
					}
				}
			}
		}

		// Generate income if near patch (for building's team)
		if building.NearPatch {
			building.IncomeTimer = building.IncomeTimer.Add(DtFixed)
			if building.IncomeTimer.Gte(fixed.One) {
				g.Gold[building.Team] += IncomePerSecond
				building.IncomeTimer = fixed.Zero
			}
		}
	})
}

func (g *RtsGame) rebuildUnitGrid() {
	// Clear grid counts
	for row := range g.unitGridCounts {
		for col := range g.unitGridCounts[row] {
			g.unitGridCounts[row][col] = 0
		}
	}

	// Populate grid with active units
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if !unit.Active {
			return
		}
		pos := components.Position.Get(entry)
		col := pos.X.ToInt() / GridCellSize
		row := pos.Y.ToInt() / GridCellSize

		// Clamp to grid bounds
		if col < 0 {
			col = 0
		} else if col >= GridCols {
			col = GridCols - 1
		}
		if row < 0 {
			row = 0
		} else if row >= GridRows {
			row = GridRows - 1
		}

		count := g.unitGridCounts[row][col]
		if count < MaxUnits {
			g.unitGrid[row][col][count] = entry
			g.unitGridCounts[row][col] = count + 1
		}
	})
}

func (g *RtsGame) updateCombat() {
	g.rebuildUnitGrid()

	four := fixed.FromInt(4)

	// All units attack enemies
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if !unit.Active {
			return
		}

		// Tick down attack timer
		if unit.AttackTimer.Gt(fixed.Zero) {
			unit.AttackTimer = unit.AttackTimer.Sub(DtFixed)
		}

		// Frame stagger: only search for targets on this unit's frame
		if unit.NetId%CombatStaggerFrames != g.frameCount%CombatStaggerFrames {
			return
		}

		pos := components.Position.Get(entry)
		unitCenterX := pos.X.Add(four)
		unitCenterY := pos.Y.Add(four)
		rangeSq := unit.Range.Mul(unit.Range)

		// Try to use cached target first
		var targetEntry *donburi.Entry
		if unit.CachedTargetId != 0 {
			if cachedEntry, ok := g.unitsByNetId[unit.CachedTargetId]; ok && cachedEntry.Valid() {
				cachedUnit := components.Unit.Get(cachedEntry)
				if cachedUnit.Active && cachedUnit.Team != unit.Team {
					cachedPos := components.Position.Get(cachedEntry)
					dx := unitCenterX.Sub(cachedPos.X.Add(four))
					dy := unitCenterY.Sub(cachedPos.Y.Add(four))
					if dx.Mul(dx).Add(dy.Mul(dy)).Lte(rangeSq) {
						targetEntry = cachedEntry // Cache hit - still valid
					}
				}
			}
		}

		// Cache miss - search for new target using spatial grid
		if targetEntry == nil {
			unit.CachedTargetId = 0 // Clear invalid cache
			targetDistSq := rangeSq

			centerCol := pos.X.ToInt() / GridCellSize
			centerRow := pos.Y.ToInt() / GridCellSize
			searchRadius := unit.Range.ToInt()/GridCellSize + 1

			for row := centerRow - searchRadius; row <= centerRow+searchRadius; row++ {
				if row < 0 || row >= GridRows {
					continue
				}
				for col := centerCol - searchRadius; col <= centerCol+searchRadius; col++ {
					if col < 0 || col >= GridCols {
						continue
					}

					count := g.unitGridCounts[row][col]
					for i := 0; i < count; i++ {
						enemyEntry := g.unitGrid[row][col][i]
						enemyUnit := components.Unit.Get(enemyEntry)
						if !enemyUnit.Active || enemyUnit.Team == unit.Team {
							continue
						}

						enemyPos := components.Position.Get(enemyEntry)
						dx := unitCenterX.Sub(enemyPos.X.Add(four))
						dy := unitCenterY.Sub(enemyPos.Y.Add(four))
						distSq := dx.Mul(dx).Add(dy.Mul(dy))

						if distSq.Lte(targetDistSq) {
							targetEntry = enemyEntry
							targetDistSq = distSq
						}
					}
				}
			}

			// Cache the new target
			if targetEntry != nil {
				unit.CachedTargetId = components.Unit.Get(targetEntry).NetId
			}
		}

		// Update engaging state based on whether enemy is in range
		// Grace period: ignore enemies for 30 frames after a move order
		inGracePeriod := g.frameCount-unit.MoveOrderFrame < 30
		if targetEntry != nil && !inGracePeriod {
			unit.Engaging = true
			// Attack if cooldown ready
			if unit.AttackTimer.Lte(fixed.Zero) {
				targetUnit := components.Unit.Get(targetEntry)
				targetPos := components.Position.Get(targetEntry)
				// Spawn projectile instead of instant damage
				g.spawnProjectile(
					unitCenterX, unitCenterY,
					targetPos.X.Add(four), targetPos.Y.Add(four),
					targetUnit.NetId,
					unit.Damage,
					unit.Team,
					unit.Type,
				)
				unit.AttackTimer = unit.AttackCooldown
			}
		} else {
			unit.Engaging = false
			unit.CachedTargetId = 0 // Clear cache when disengaging
		}
	})
}

func (g *RtsGame) updateProjectiles() {
	sixteen := fixed.FromInt(16)
	arcHeight := fixed.FromInt(12)

	g.projectileQuery.Each(g.World, func(entry *donburi.Entry) {
		proj := components.Projectile.Get(entry)
		if !proj.Active {
			return
		}

		// Move toward target
		dx := proj.TargetX.Sub(proj.X)
		dy := proj.TargetY.Sub(proj.Y)
		distSq := dx.Mul(dx).Add(dy.Mul(dy))

		// Hit detection (within 4 pixels, distSq < 16)
		if distSq.Lt(sixteen) {
			// Apply damage to target if still alive
			if targetEntry, ok := g.unitsByNetId[proj.TargetNetId]; ok && targetEntry.Valid() {
				targetUnit := components.Unit.Get(targetEntry)
				if targetUnit.Active {
					targetUnit.Health = targetUnit.Health.Sub(proj.Damage)
				}
			}

			// Tank shells deal splash damage
			if proj.UnitType == components.UnitTank {
				splashDmg := proj.Damage.Mul(fixed.Fixed(TankSplashDamage))
				g.applySplashDamage(proj.X, proj.Y, splashDmg, proj.Team, proj.TargetNetId)
				g.spawnExplosion(proj.X.ToFloat(), proj.Y.ToFloat())
			}

			proj.Active = false
			return
		}

		// Move projectile using inverse sqrt
		if distSq.Gt(fixed.Zero) {
			invSqrt := fixed.InvSqrt(distSq)
			vx := dx.Mul(proj.Speed).Mul(invSqrt)
			vy := dy.Mul(proj.Speed).Mul(invSqrt)
			proj.X = proj.X.Add(vx)
			proj.Y = proj.Y.Add(vy)

			// Update progress for arc calculation
			if proj.TotalDist.Gt(fixed.Zero) {
				remaining := fixed.Sqrt(distSq)
				proj.Progress = fixed.One.Sub(remaining.Div(proj.TotalDist))
			}

			// Calculate arc height for tank shells (parabolic)
			if proj.UnitType == components.UnitTank {
				// Arc peaks at 50% progress: z = 4 * h * p * (1 - p)
				proj.Z = fixed.FromInt(4).Mul(arcHeight).Mul(proj.Progress).Mul(fixed.One.Sub(proj.Progress))
			}
		}
	})
}

func (g *RtsGame) applySplashDamage(x, y, damage fixed.Fixed, attackerTeam, excludeNetId int) {
	radiusSq := fixed.FromInt(TankSplashRadius * TankSplashRadius)
	four := fixed.FromInt(4)

	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if !unit.Active || unit.Team == attackerTeam || unit.NetId == excludeNetId {
			return
		}

		pos := components.Position.Get(entry)
		centerX := pos.X.Add(four)
		centerY := pos.Y.Add(four)

		dx := centerX.Sub(x)
		dy := centerY.Sub(y)
		distSq := dx.Mul(dx).Add(dy.Mul(dy))

		if distSq.Lt(radiusSq) {
			unit.Health = unit.Health.Sub(damage)
		}
	})
}

func (g *RtsGame) spawnExplosion(x, y float32) {
	for i := range g.explosions {
		if !g.explosions[i].Active {
			g.explosions[i] = Explosion{
				Active: true,
				X:      x,
				Y:      y,
				Timer:  10, // 10 frames (~167ms at 60fps)
				Radius: 2,
			}
			return
		}
	}
}

func (g *RtsGame) updateExplosions() {
	for i := range g.explosions {
		if !g.explosions[i].Active {
			continue
		}
		g.explosions[i].Timer--
		if g.explosions[i].Timer <= 0 {
			g.explosions[i].Active = false
		} else {
			// Expand radius over lifetime (4 -> 20 pixels)
			progress := 1.0 - float32(g.explosions[i].Timer)/10.0
			g.explosions[i].Radius = 4 + int(progress*16)
		}
	}
}

func (g *RtsGame) removeDeadUnits() {
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if unit.Active && unit.Health.Lte(fixed.Zero) {
			unit.Active = false // Return to pool
		}
	})
}

var cursorSnapRadius = fixed.FromInt(12)

func (g *RtsGame) snapCursorToUnit() {
	localTeam := netcmd.GetLocalTeam()
	var closest *donburi.Entry
	closestDistSq := cursorSnapRadius.Mul(cursorSnapRadius)
	four := fixed.FromInt(4)
	cursorX := fixed.FromFloat(g.Cursor.X)
	cursorY := fixed.FromFloat(g.Cursor.Y)

	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if !unit.Active || unit.Team != localTeam { // Only snap to local team units
			return
		}

		pos := components.Position.Get(entry)
		centerX := pos.X.Add(four)
		centerY := pos.Y.Add(four)

		dx := cursorX.Sub(centerX)
		dy := cursorY.Sub(centerY)
		distSq := dx.Mul(dx).Add(dy.Mul(dy))

		if distSq.Lt(closestDistSq) {
			closestDistSq = distSq
			closest = entry
		}
	})

	if closest != nil {
		pos := components.Position.Get(closest)
		g.Cursor.X = pos.X.Add(four).ToFloat()
		g.Cursor.Y = pos.Y.Add(four).ToFloat()
	}
}

func (g *RtsGame) checkVictory() {
	localTeam := netcmd.GetLocalTeam()
	// Check if any active enemy units remain
	enemyCount := 0
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if unit.Active && unit.Team != localTeam {
			enemyCount++
		}
	})

	if enemyCount == 0 {
		g.State = StateVictory
	}
}

// collectMinimapDots populates the pre-allocated minimap dots array (zero allocations)
func (g *RtsGame) collectMinimapDots() []MinimapDot {
	localTeam := netcmd.GetLocalTeam()
	g.minimapDotCount = 0

	// Add resources (yellow)
	g.resourceQuery.Each(g.World, func(entry *donburi.Entry) {
		resource := components.Resource.Get(entry)
		if !resource.Active {
			return
		}
		pos := components.Position.Get(entry)
		g.minimapDots[g.minimapDotCount] = MinimapDot{X: pos.X.ToFloat() + 8, Y: pos.Y.ToFloat() + 8, Color: 10, Size: 1}
		g.minimapDotCount++
	})

	// Add buildings
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		building := components.Building.Get(entry)
		if !building.Active {
			return
		}
		pos := components.Position.Get(entry)
		color := 8 // Green for local team
		if building.Team != localTeam {
			color = 12 // Blue for enemy
		}
		g.minimapDots[g.minimapDotCount] = MinimapDot{X: pos.X.ToFloat() + 8, Y: pos.Y.ToFloat() + 8, Color: color, Size: 2}
		g.minimapDotCount++
	})

	// Add units
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		unit := components.Unit.Get(entry)
		if !unit.Active {
			return
		}
		pos := components.Position.Get(entry)
		color := 8 // Green for local team
		if unit.Team != localTeam {
			color = 12 // Blue for enemy
		}
		g.minimapDots[g.minimapDotCount] = MinimapDot{X: pos.X.ToFloat() + 4, Y: pos.Y.ToFloat() + 4, Color: color, Size: 1}
		g.minimapDotCount++
	})

	return g.minimapDots[:g.minimapDotCount]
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
		resource := components.Resource.Get(entry)
		if !resource.Active {
			return
		}
		pos := components.Position.Get(entry)
		sx := int(pos.X.ToFloat() - camX)
		sy := int(pos.Y.ToFloat() - camY)

		// Skip if off screen
		if sx < -16 || sx > ScreenW+16 || sy < -16 || sy > ScreenH+16 {
			return
		}

		DrawResourcePatch(sx, sy)
	})

	// Draw buildings
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		building := components.Building.Get(entry)
		if !building.Active {
			return
		}
		pos := components.Position.Get(entry)
		sel := components.Selectable.Get(entry)

		sx := int(pos.X.ToFloat() - camX)
		sy := int(pos.Y.ToFloat() - camY)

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
		if building.Producing && building.ProduceTime.Gt(fixed.Zero) {
			progress := building.ProduceTimer.Div(building.ProduceTime).ToFloat()
			DrawProductionBar(sx, sy+18, progress, 16)
		}

		// Harvester active indicator
		if building.Type == components.BuildingHarvester && building.NearPatch {
			DrawHarvesterActive(sx, sy)
		}

		// Rally flag
		if building.RallySet {
			rx := int(building.RallyX.ToFloat() - camX)
			ry := int(building.RallyY.ToFloat() - camY)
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
		unit := components.Unit.Get(entry)
		if !unit.Active {
			return
		}

		pos := components.Position.Get(entry)
		sel := components.Selectable.Get(entry)

		sx := int(pos.X.ToFloat() - camX)
		sy := int(pos.Y.ToFloat() - camY)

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
		DrawHealthBar(sx, sy-3, unit.Health.ToFloat(), unit.MaxHealth.ToFloat(), 8)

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
				tx := int(target.X.ToFloat() - camX)
				ty := int(target.Y.ToFloat() - camY)
				p8.Line(sx+4, sy+4, tx, ty)
			}
		}
	})

	// Draw projectiles
	g.projectileQuery.Each(g.World, func(entry *donburi.Entry) {
		proj := components.Projectile.Get(entry)
		if !proj.Active {
			return
		}

		sx := int(proj.X.ToFloat() - camX)
		sy := int(proj.Y.ToFloat() - camY)

		// Skip if off screen (account for arc height)
		if sx < -4 || sx > ScreenW+4 || sy < -20 || sy > ScreenH+4 {
			return
		}

		DrawProjectile(sx, sy, proj.Z.ToFloat(), proj.Team, proj.UnitType)
	})

	// Draw explosions
	for i := range g.explosions {
		if !g.explosions[i].Active {
			continue
		}
		sx := int(g.explosions[i].X - camX)
		sy := int(g.explosions[i].Y - camY)
		if sx < -10 || sx > ScreenW+10 || sy < -10 || sy > ScreenH+10 {
			continue
		}
		DrawExplosion(sx, sy, g.explosions[i].Radius, g.explosions[i].Timer)
	}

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

	// Entity count and estimated game data (only active entities)
	unitCount := 0
	buildingCount := 0
	resourceCount := 0
	g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
		if components.Unit.Get(entry).Active {
			unitCount++
		}
	})
	g.buildingQuery.Each(g.World, func(entry *donburi.Entry) {
		if components.Building.Get(entry).Active {
			buildingCount++
		}
	})
	g.resourceQuery.Each(g.World, func(entry *donburi.Entry) {
		if components.Resource.Get(entry).Active {
			resourceCount++
		}
	})

	// Estimated bytes: Unit ~60B, Building ~50B, Resource ~12B + ECS overhead ~100B/entity
	gameBytes := unitCount*160 + buildingCount*150 + resourceCount*112
	p8.Color(6)
	p8.Print("Ent: "+itoa(unitCount+buildingCount+resourceCount), 2, 18)
	p8.Print("~"+itoa(gameBytes)+"B", 2, 26)

	g.frameCount++

	localTeam := netcmd.GetLocalTeam()

	// Gold display
	p8.Color(10)
	p8.Print("Gold: "+itoa(g.Gold[localTeam]), ScreenW-50, 2)

	// Minimap (zero allocations via pre-allocated array)
	minimapDots := g.collectMinimapDots()
	DrawMinimap(camX, camY, minimapDots)

	// Draw radial menu on top
	if g.Menu.Active {
		g.Menu.Draw(g.Gold[localTeam])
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

