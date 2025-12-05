package components

import (
	"github.com/yohamta/donburi"

	"retro/fixed"
)

type PositionData struct {
	X, Y fixed.Fixed
}

type VelocityData struct {
	X, Y fixed.Fixed
}

type SelectableData struct {
	Selected bool
}

type UnitType int

const (
	UnitMarine UnitType = iota
	UnitTank
	UnitSniper
)

type UnitData struct {
	Active         bool // Pool: false = available slot
	NetId          int  // Stable network ID for multiplayer
	Team           int
	Type           UnitType
	Speed          fixed.Fixed
	Damage         fixed.Fixed
	Range          fixed.Fixed
	Health         fixed.Fixed
	MaxHealth      fixed.Fixed
	AttackCooldown fixed.Fixed // Time between attacks
	AttackTimer    fixed.Fixed // Current cooldown (0 = ready to attack)
	Engaging       bool        // True when actively attacking (stops movement)
	MoveOrderFrame int         // Frame when last move order was given (grace period for disengaging)
	CachedTargetId int         // Cached attack target NetId (0 = no cached target)
}

type TargetData struct {
	X, Y   fixed.Fixed
	Active bool
}

type BuildingType int

const (
	BuildingHarvester BuildingType = iota
	BuildingBarracks
	BuildingFactory
	BuildingRange
)

type BuildingData struct {
	Active         bool // Pool: false = available slot
	Type           BuildingType
	Team           int
	RallyX, RallyY fixed.Fixed
	RallySet       bool
	// Production
	Producing    bool
	ProduceType  UnitType
	ProduceTime  fixed.Fixed
	ProduceTimer fixed.Fixed
	QueueCount   int
	// Harvester income
	IncomeTimer fixed.Fixed // Accumulates time, pays out every second
	NearPatch   bool        // True if within range of a resource patch
}

type ResourceData struct {
	Active bool // Pool: false = available slot
	Amount int
}

type ProjectileData struct {
	Active      bool        // Pool: false = available slot
	X, Y        fixed.Fixed // Current position
	Z           fixed.Fixed // Height for arc (tank shells)
	TargetX     fixed.Fixed // Target position
	TargetY     fixed.Fixed
	TargetNetId int         // Target unit's NetId (for damage on hit)
	Damage      fixed.Fixed // Damage to deal on hit
	Speed       fixed.Fixed // Movement speed
	Team        int         // Which team fired this (for coloring)
	UnitType    UnitType    // Which unit type fired (for visuals)
	Progress    fixed.Fixed // 0-1 travel progress (for arc calculation)
	TotalDist   fixed.Fixed // Total distance to travel
}

var (
	Position   = donburi.NewComponentType[PositionData]()
	Velocity   = donburi.NewComponentType[VelocityData]()
	Selectable = donburi.NewComponentType[SelectableData]()
	Unit       = donburi.NewComponentType[UnitData]()
	Target     = donburi.NewComponentType[TargetData]()
	Building   = donburi.NewComponentType[BuildingData]()
	Resource   = donburi.NewComponentType[ResourceData]()
	Projectile = donburi.NewComponentType[ProjectileData]()
)
