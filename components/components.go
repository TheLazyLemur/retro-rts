package components

import "github.com/yohamta/donburi"

type PositionData struct {
	X, Y float32
}

type VelocityData struct {
	X, Y float32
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
	Speed          float32
	Damage         float32
	Range          float32
	Health         float32
	MaxHealth      float32
	AttackCooldown float32 // Time between attacks
	AttackTimer    float32 // Current cooldown (0 = ready to attack)
	Engaging       bool    // True when actively attacking (stops movement)
	MoveOrderFrame int     // Frame when last move order was given (grace period for disengaging)
}

type TargetData struct {
	X, Y   float32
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
	RallyX, RallyY float32
	RallySet       bool
	// Production
	Producing    bool
	ProduceType  UnitType
	ProduceTime  float32
	ProduceTimer float32
	QueueCount   int
	// Harvester income
	IncomeTimer float32 // Accumulates time, pays out every second
	NearPatch   bool    // True if within range of a resource patch
}

type ResourceData struct {
	Active bool // Pool: false = available slot
	Amount int
}

type ProjectileData struct {
	Active       bool     // Pool: false = available slot
	X, Y         float32  // Current position
	Z            float32  // Height for arc (tank shells)
	TargetX      float32  // Target position
	TargetY      float32
	TargetNetId  int      // Target unit's NetId (for damage on hit)
	Damage       float32  // Damage to deal on hit
	Speed        float32  // Movement speed
	Team         int      // Which team fired this (for coloring)
	UnitType     UnitType // Which unit type fired (for visuals)
	Progress     float32  // 0-1 travel progress (for arc calculation)
	TotalDist    float32  // Total distance to travel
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
