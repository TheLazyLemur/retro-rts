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

var (
	Position   = donburi.NewComponentType[PositionData]()
	Velocity   = donburi.NewComponentType[VelocityData]()
	Selectable = donburi.NewComponentType[SelectableData]()
	Unit       = donburi.NewComponentType[UnitData]()
	Target     = donburi.NewComponentType[TargetData]()
	Building   = donburi.NewComponentType[BuildingData]()
	Resource   = donburi.NewComponentType[ResourceData]()
)
