package components

import "github.com/yohamta/donburi"

type PositionData struct {
	X, Y float32
}

type VelocityData struct {
	X, Y float32
}

var (
	Position = donburi.NewComponentType[PositionData]()
	Velocity = donburi.NewComponentType[VelocityData]()
)
