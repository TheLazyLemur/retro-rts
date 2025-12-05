package game

import (
	"retro/components"
	"retro/fixed"
	"testing"

	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func setupTestWorld() (donburi.World, *donburi.Query) {
	world := donburi.NewWorld()
	query := donburi.NewQuery(filter.Contains(components.Position, components.Selectable))
	return world, query
}

func createUnit(world donburi.World, x, y float32) *donburi.Entry {
	entry := world.Entry(world.Create(components.Position, components.Selectable, components.Unit))
	pos := components.Position.Get(entry)
	pos.X = fixed.FromFloat(x)
	pos.Y = fixed.FromFloat(y)
	// Mark as active player unit so isPlayerTeam returns true
	unit := components.Unit.Get(entry)
	unit.Active = true
	unit.Team = 1
	return entry
}

func TestSelectAtPoint_DirectHit(t *testing.T) {
	world, query := setupTestWorld()
	entry := createUnit(world, 50, 50)
	sel := &Selection{}

	// Click directly on unit (unit spans 50-58)
	name := sel.SelectAtPoint(world, query, 54, 54)

	if name == "" {
		t.Error("expected to find unit with direct hit")
	}
	if !components.Selectable.Get(entry).Selected {
		t.Error("expected unit to be selected")
	}
}

func TestSelectAtPoint_ClickNearUnit(t *testing.T) {
	world, query := setupTestWorld()
	entry := createUnit(world, 50, 50)
	sel := &Selection{}

	// Click 5 pixels away from unit edge (unit spans 50-58, click at 63, 54)
	name := sel.SelectAtPoint(world, query, 63, 54)

	if name == "" {
		t.Error("expected to find unit when clicking near it")
	}
	if !components.Selectable.Get(entry).Selected {
		t.Error("expected unit to be selected when clicking near it")
	}
}

func TestSelectAtPoint_ClickTooFar(t *testing.T) {
	world, query := setupTestWorld()
	entry := createUnit(world, 50, 50)
	sel := &Selection{}

	// Click 20 pixels away from unit edge (unit spans 50-58, click at 78, 54)
	name := sel.SelectAtPoint(world, query, 78, 54)

	if name != "" {
		t.Error("expected not to find unit when clicking too far away")
	}
	if components.Selectable.Get(entry).Selected {
		t.Error("expected unit to not be selected when clicking too far")
	}
}

func TestSelectAtPoint_SelectsClosestUnit(t *testing.T) {
	world, query := setupTestWorld()
	farUnit := createUnit(world, 30, 50)
	closeUnit := createUnit(world, 60, 50)
	sel := &Selection{}

	// Click between units but closer to closeUnit (click at 55, 50)
	// farUnit center is at 34, closeUnit center is at 64
	name := sel.SelectAtPoint(world, query, 55, 50)

	if name == "" {
		t.Error("expected to find a unit")
	}
	if components.Selectable.Get(farUnit).Selected {
		t.Error("expected far unit to not be selected")
	}
	if !components.Selectable.Get(closeUnit).Selected {
		t.Error("expected close unit to be selected")
	}
}

func TestSelectAtPoint_NoUnits(t *testing.T) {
	world, query := setupTestWorld()
	sel := &Selection{}

	name := sel.SelectAtPoint(world, query, 50, 50)

	if name != "" {
		t.Error("expected not to find any unit when none exist")
	}
}
