package game

import (
	"github.com/yohamta/donburi"
	"retro/components"
	"retro/fixed"
	"retro/game/netcmd"
)

const (
	GroupNone = 0
	Group1    = 1
	Group2    = 2
	GroupAll  = 3
)

type Selection struct {
	CurrentGroup int
	Group1       []donburi.Entity
	Group2       []donburi.Entity
}

func NewSelection() *Selection {
	return &Selection{
		CurrentGroup: GroupNone,
		Group1:       make([]donburi.Entity, 0, MaxUnits),
		Group2:       make([]donburi.Entity, 0, MaxUnits),
	}
}

func (s *Selection) CycleGroup() {
	s.CurrentGroup++
	if s.CurrentGroup > GroupAll {
		s.CurrentGroup = Group1
	}
}

func (s *Selection) AssignToGroup1(world donburi.World, query *donburi.Query) {
	s.Group1 = s.Group1[:0]
	query.Each(world, func(entry *donburi.Entry) {
		sel := components.Selectable.Get(entry)
		if sel.Selected {
			s.Group1 = append(s.Group1, entry.Entity())
		}
	})
}

func (s *Selection) AssignToGroup2(world donburi.World, query *donburi.Query) {
	s.Group2 = s.Group2[:0]
	query.Each(world, func(entry *donburi.Entry) {
		sel := components.Selectable.Get(entry)
		if sel.Selected {
			s.Group2 = append(s.Group2, entry.Entity())
		}
	})
}

func (s *Selection) SelectGroup(world donburi.World, query *donburi.Query) {
	// First deselect all
	query.Each(world, func(entry *donburi.Entry) {
		sel := components.Selectable.Get(entry)
		sel.Selected = false
	})

	var group []donburi.Entity
	switch s.CurrentGroup {
	case Group1:
		group = s.Group1
	case Group2:
		group = s.Group2
	case GroupAll:
		// Select all local team units
		query.Each(world, func(entry *donburi.Entry) {
			if !isLocalTeam(entry) {
				return
			}
			sel := components.Selectable.Get(entry)
			sel.Selected = true
		})
		return
	}

	// Select entities in group
	for _, entity := range group {
		entry := world.Entry(entity)
		if entry.Valid() && entry.HasComponent(components.Selectable) {
			sel := components.Selectable.Get(entry)
			sel.Selected = true
		}
	}
}

const (
	unitSize           float32 = 8
	maxSelectionRadius float32 = 12
)

// isLocalTeam returns true if the entity belongs to the local player's team and is active
func isLocalTeam(entry *donburi.Entry) bool {
	localTeam := netcmd.GetLocalTeam()
	if entry.HasComponent(components.Unit) {
		unit := components.Unit.Get(entry)
		return unit.Active && unit.Team == localTeam
	}
	if entry.HasComponent(components.Building) {
		building := components.Building.Get(entry)
		return building.Active && building.Team == localTeam
	}
	return false
}

// getEntityName returns a display name for the entity (unit type or building type)
func getEntityName(entry *donburi.Entry) string {
	if entry.HasComponent(components.Unit) {
		unit := components.Unit.Get(entry)
		switch unit.Type {
		case components.UnitMarine:
			return "Marine"
		case components.UnitTank:
			return "Tank"
		case components.UnitSniper:
			return "Sniper"
		}
	}
	if entry.HasComponent(components.Building) {
		building := components.Building.Get(entry)
		switch building.Type {
		case components.BuildingBarracks:
			return "Barracks"
		case components.BuildingFactory:
			return "Factory"
		case components.BuildingRange:
			return "Range"
		case components.BuildingHarvester:
			return "Harvester"
		}
	}
	return "Entity"
}

// SelectAtPoint selects entity at point, returns name of selected entity or empty string
func (s *Selection) SelectAtPoint(world donburi.World, query *donburi.Query, x, y float32) string {
	xf := fixed.FromFloat(x)
	yf := fixed.FromFloat(y)
	unitSizeF := fixed.FromInt(int(unitSize))

	// First pass: check for direct hit (player units only)
	var directHit *donburi.Entry
	query.Each(world, func(entry *donburi.Entry) {
		if directHit != nil {
			return
		}
		if !isLocalTeam(entry) {
			return
		}
		pos := components.Position.Get(entry)
		if xf.Gte(pos.X) && xf.Lte(pos.X.Add(unitSizeF)) && yf.Gte(pos.Y) && yf.Lte(pos.Y.Add(unitSizeF)) {
			directHit = entry
		}
	})

	if directHit != nil {
		components.Selectable.Get(directHit).Selected = true
		return getEntityName(directHit)
	}

	// Second pass: find closest player unit within reasonable distance
	var closest *donburi.Entry
	maxRadiusF := fixed.FromFloat(maxSelectionRadius)
	closestDistSq := maxRadiusF.Mul(maxRadiusF)
	halfUnitSize := fixed.FromInt(int(unitSize / 2))

	query.Each(world, func(entry *donburi.Entry) {
		if !isLocalTeam(entry) {
			return
		}
		pos := components.Position.Get(entry)
		centerX := pos.X.Add(halfUnitSize)
		centerY := pos.Y.Add(halfUnitSize)
		dx := xf.Sub(centerX)
		dy := yf.Sub(centerY)
		distSq := dx.Mul(dx).Add(dy.Mul(dy))

		if distSq.Lt(closestDistSq) {
			closestDistSq = distSq
			closest = entry
		}
	})

	if closest != nil {
		components.Selectable.Get(closest).Selected = true
		return getEntityName(closest)
	}

	return ""
}

func (s *Selection) SelectInBox(world donburi.World, query *donburi.Query, x1, y1, x2, y2 float32) int {
	x1f := fixed.FromFloat(x1)
	y1f := fixed.FromFloat(y1)
	x2f := fixed.FromFloat(x2)
	y2f := fixed.FromFloat(y2)
	four := fixed.FromInt(4)

	count := 0
	query.Each(world, func(entry *donburi.Entry) {
		if !isLocalTeam(entry) {
			return
		}
		pos := components.Position.Get(entry)
		sel := components.Selectable.Get(entry)

		// Check if unit center is in box
		ux := pos.X.Add(four)
		uy := pos.Y.Add(four)
		if ux.Gte(x1f) && ux.Lte(x2f) && uy.Gte(y1f) && uy.Lte(y2f) {
			sel.Selected = true
			count++
		}
	})
	return count
}

func (s *Selection) DeselectAll(world donburi.World, query *donburi.Query) {
	query.Each(world, func(entry *donburi.Entry) {
		sel := components.Selectable.Get(entry)
		sel.Selected = false
	})
}

func (s *Selection) CommandSelectedTo(world donburi.World, query *donburi.Query, x, y float32) {
	xf := fixed.FromFloat(x)
	yf := fixed.FromFloat(y)
	query.Each(world, func(entry *donburi.Entry) {
		if !isLocalTeam(entry) {
			return
		}
		sel := components.Selectable.Get(entry)
		if !sel.Selected {
			return
		}
		if entry.HasComponent(components.Target) {
			target := components.Target.Get(entry)
			target.X = xf
			target.Y = yf
			target.Active = true
		}
	})
}
