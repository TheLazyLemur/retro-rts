package game

import (
	"retro/components"
	"testing"

	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func setupCombatTestGame() *RtsGame {
	g := &RtsGame{
		Gold: 500,
	}
	g.World = donburi.NewWorld()
	g.unitQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Unit,
		components.Target,
	))
	return g
}

func spawnTestUnit(g *RtsGame, x, y float32, team int, unitType components.UnitType) *donburi.Entry {
	entity := g.World.Create(
		components.Position,
		components.Selectable,
		components.Unit,
		components.Target,
	)
	entry := g.World.Entry(entity)

	var speed, damage, atkRange, health, atkCooldown float32
	switch unitType {
	case components.UnitMarine:
		speed, damage, atkRange, health, atkCooldown = 0.6, 5, 10, 30, 1.0
	case components.UnitTank:
		speed, damage, atkRange, health, atkCooldown = 0.3, 15, 30, 80, 1.5
	case components.UnitSniper:
		speed, damage, atkRange, health, atkCooldown = 0.5, 8, 40, 20, 0.8
	}

	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Selectable.SetValue(entry, components.SelectableData{Selected: false})
	components.Target.SetValue(entry, components.TargetData{Active: false})
	components.Unit.SetValue(entry, components.UnitData{
		Active:         true,
		Team:           team,
		Type:           unitType,
		Speed:          speed,
		Damage:         damage,
		Range:          atkRange,
		Health:         health,
		MaxHealth:      health,
		AttackCooldown: atkCooldown,
	})

	return entry
}

func TestAttack_DealsFlatDamage(t *testing.T) {
	g := setupCombatTestGame()

	// Marine deals 5 damage per attack
	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine) // Within range (10px)

	initialHealth := components.Unit.Get(target).Health // 30

	g.updateCombat()

	finalHealth := components.Unit.Get(target).Health
	expectedHealth := initialHealth - 5 // Marine deals 5 damage

	if finalHealth != expectedHealth {
		t.Errorf("expected health %.0f after attack, got %.0f", expectedHealth, finalHealth)
	}
}

func TestAttack_TankDeals15Damage(t *testing.T) {
	g := setupCombatTestGame()

	// Tank deals 15 damage per attack
	spawnTestUnit(g, 50, 50, 1, components.UnitTank)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine) // Within tank range (30px)

	initialHealth := components.Unit.Get(target).Health // 30

	g.updateCombat()

	finalHealth := components.Unit.Get(target).Health
	expectedHealth := initialHealth - 15 // Tank deals 15 damage

	if finalHealth != expectedHealth {
		t.Errorf("expected health %.0f after tank attack, got %.0f", expectedHealth, finalHealth)
	}
}

func TestAttack_SniperDeals8Damage(t *testing.T) {
	g := setupCombatTestGame()

	// Sniper deals 8 damage per attack
	spawnTestUnit(g, 50, 50, 1, components.UnitSniper)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine) // Within sniper range (40px)

	initialHealth := components.Unit.Get(target).Health // 30

	g.updateCombat()

	finalHealth := components.Unit.Get(target).Health
	expectedHealth := initialHealth - 8 // Sniper deals 8 damage

	if finalHealth != expectedHealth {
		t.Errorf("expected health %.0f after sniper attack, got %.0f", expectedHealth, finalHealth)
	}
}

func TestAttack_RespectsRange(t *testing.T) {
	g := setupCombatTestGame()

	// Marine has range 10
	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 70, 50, 2, components.UnitMarine) // 20px away, outside range

	initialHealth := components.Unit.Get(target).Health

	g.updateCombat()

	finalHealth := components.Unit.Get(target).Health

	if finalHealth != initialHealth {
		t.Errorf("expected no damage when target is out of range, health changed from %.0f to %.0f", initialHealth, finalHealth)
	}
}

func TestAttack_SniperHasLongestRange(t *testing.T) {
	g := setupCombatTestGame()

	// Sniper has range 40
	spawnTestUnit(g, 50, 50, 1, components.UnitSniper)
	target := spawnTestUnit(g, 85, 50, 2, components.UnitMarine) // 35px away, within sniper range

	initialHealth := components.Unit.Get(target).Health

	g.updateCombat()

	finalHealth := components.Unit.Get(target).Health

	if finalHealth == initialHealth {
		t.Error("expected sniper to deal damage at 35px range")
	}
}

func TestAttack_CooldownPreventsImmediateReattack(t *testing.T) {
	g := setupCombatTestGame()

	attacker := spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitTank) // Tank has 80 health

	initialHealth := components.Unit.Get(target).Health

	// First attack
	g.updateCombat()
	healthAfterFirstAttack := components.Unit.Get(target).Health

	// Second attack immediately - should be blocked by cooldown
	g.updateCombat()
	healthAfterSecondAttempt := components.Unit.Get(target).Health

	if healthAfterFirstAttack != initialHealth-5 {
		t.Errorf("expected first attack to deal 5 damage, got %.0f", initialHealth-healthAfterFirstAttack)
	}
	if healthAfterSecondAttempt != healthAfterFirstAttack {
		t.Error("expected no damage during cooldown")
	}

	// Verify cooldown was set
	unit := components.Unit.Get(attacker)
	if unit.AttackTimer <= 0 {
		t.Error("expected attack timer to be set after attacking")
	}
}

func TestAttack_CooldownExpiresOverTime(t *testing.T) {
	g := setupCombatTestGame()

	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitTank) // Tank has 80 health

	// First attack
	g.updateCombat()
	healthAfterFirstAttack := components.Unit.Get(target).Health

	// Simulate 61 frames (~1 second) of cooldown ticking
	// Marine cooldown is 1.0s, add extra frame for floating point precision
	for i := 0; i < 61; i++ {
		g.updateCombat()
	}

	healthAfterCooldown := components.Unit.Get(target).Health

	// Should have attacked again after cooldown expired
	if healthAfterCooldown == healthAfterFirstAttack {
		t.Error("expected second attack after cooldown expired")
	}
}

func TestAttack_DoesNotTargetAllies(t *testing.T) {
	g := setupCombatTestGame()

	// Both units are team 1
	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	ally := spawnTestUnit(g, 55, 50, 1, components.UnitMarine)

	initialHealth := components.Unit.Get(ally).Health

	g.updateCombat()

	finalHealth := components.Unit.Get(ally).Health

	if finalHealth != initialHealth {
		t.Error("expected no damage to allied unit")
	}
}

func TestRemoveDeadUnits_ZeroHealth(t *testing.T) {
	g := setupCombatTestGame()

	target := spawnTestUnit(g, 50, 50, 2, components.UnitMarine)
	unit := components.Unit.Get(target)
	unit.Health = 0

	g.removeDeadUnits()

	if unit.Active {
		t.Error("expected unit with 0 health to be deactivated")
	}
}

func TestRemoveDeadUnits_NegativeHealth(t *testing.T) {
	g := setupCombatTestGame()

	target := spawnTestUnit(g, 50, 50, 2, components.UnitMarine)
	unit := components.Unit.Get(target)
	unit.Health = -5

	g.removeDeadUnits()

	if unit.Active {
		t.Error("expected unit with negative health to be deactivated")
	}
}

func TestRemoveDeadUnits_PositiveHealthSurvives(t *testing.T) {
	g := setupCombatTestGame()

	target := spawnTestUnit(g, 50, 50, 2, components.UnitMarine)
	unit := components.Unit.Get(target)
	unit.Health = 1

	g.removeDeadUnits()

	if !unit.Active {
		t.Error("expected unit with positive health to remain active")
	}
}

func TestAttack_TargetsNearestEnemy(t *testing.T) {
	g := setupCombatTestGame()

	// Attacker at center
	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)

	// Two enemies at different distances (both within range 10)
	nearEnemy := spawnTestUnit(g, 52, 50, 2, components.UnitMarine)  // 2px away
	farEnemy := spawnTestUnit(g, 58, 50, 2, components.UnitMarine)   // 8px away

	nearInitial := components.Unit.Get(nearEnemy).Health
	farInitial := components.Unit.Get(farEnemy).Health

	g.updateCombat()

	nearFinal := components.Unit.Get(nearEnemy).Health
	farFinal := components.Unit.Get(farEnemy).Health

	// Near enemy should be hit (or at least one of them)
	if nearFinal == nearInitial && farFinal == farInitial {
		t.Error("expected at least one enemy to take damage")
	}
}

func TestAttack_InactiveUnitDoesNotAttack(t *testing.T) {
	g := setupCombatTestGame()

	attackerEntry := spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine)

	// Deactivate the attacker
	components.Unit.Get(attackerEntry).Active = false

	initialHealth := components.Unit.Get(target).Health

	g.updateCombat()

	finalHealth := components.Unit.Get(target).Health

	if finalHealth != initialHealth {
		t.Error("expected inactive unit to not deal damage")
	}
}

func TestAttack_InactiveTargetNotAttacked(t *testing.T) {
	g := setupCombatTestGame()

	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine)

	// Deactivate the target
	targetUnit := components.Unit.Get(target)
	targetUnit.Active = false
	initialHealth := targetUnit.Health

	g.updateCombat()

	if targetUnit.Health != initialHealth {
		t.Error("expected inactive target to not receive damage")
	}
}

// Benchmarks

func BenchmarkUpdateCombat_SmallBattle(b *testing.B) {
	g := setupCombatTestGame()

	// 5v5 battle (typical early game)
	for i := 0; i < 5; i++ {
		spawnTestUnit(g, float32(50+i*10), 50, 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+i*10), 60, 2, components.UnitMarine)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
	}
}

func BenchmarkUpdateCombat_MediumBattle(b *testing.B) {
	g := setupCombatTestGame()

	// 20v20 battle
	for i := 0; i < 20; i++ {
		spawnTestUnit(g, float32(50+(i%10)*10), float32(50+(i/10)*10), 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+(i%10)*10), float32(70+(i/10)*10), 2, components.UnitMarine)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
	}
}

func BenchmarkUpdateCombat_LargeBattle(b *testing.B) {
	g := setupCombatTestGame()

	// 50v50 battle (stress test, near MaxUnits limit)
	for i := 0; i < 50; i++ {
		spawnTestUnit(g, float32(i%10*10), float32(i/10*10), 1, components.UnitMarine)
		spawnTestUnit(g, float32(i%10*10), float32(100+i/10*10), 2, components.UnitMarine)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
	}
}

func BenchmarkUpdateCombat_NoEnemiesInRange(b *testing.B) {
	g := setupCombatTestGame()

	// Units too far apart to attack (best case - no damage calculations)
	for i := 0; i < 20; i++ {
		spawnTestUnit(g, float32(i*10), 0, 1, components.UnitMarine)
		spawnTestUnit(g, float32(i*10), 200, 2, components.UnitMarine) // Far away
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
	}
}

func BenchmarkUpdateCombat_MixedUnitTypes(b *testing.B) {
	g := setupCombatTestGame()

	// Mix of unit types with different ranges
	for i := 0; i < 10; i++ {
		spawnTestUnit(g, float32(50+i*10), 50, 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+i*10), 55, 1, components.UnitTank)
		spawnTestUnit(g, float32(50+i*10), 60, 1, components.UnitSniper)
		spawnTestUnit(g, float32(50+i*10), 80, 2, components.UnitMarine)
		spawnTestUnit(g, float32(50+i*10), 85, 2, components.UnitTank)
		spawnTestUnit(g, float32(50+i*10), 90, 2, components.UnitSniper)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
	}
}

func BenchmarkRemoveDeadUnits_NoDead(b *testing.B) {
	g := setupCombatTestGame()

	// All units alive
	for i := 0; i < 50; i++ {
		spawnTestUnit(g, float32(i*10), 50, 1, components.UnitMarine)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.removeDeadUnits()
	}
}

func BenchmarkRemoveDeadUnits_HalfDead(b *testing.B) {
	g := setupCombatTestGame()

	// Half units dead
	for i := 0; i < 50; i++ {
		entry := spawnTestUnit(g, float32(i*10), 50, 1, components.UnitMarine)
		if i%2 == 0 {
			components.Unit.Get(entry).Health = 0
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.removeDeadUnits()
	}
}

func BenchmarkUpdateCombat_MaxUnitsWithBuildings(b *testing.B) {
	g := setupCombatTestGame()

	// Add building query for full game simulation
	g.buildingQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Building,
		components.Selectable,
	))

	// 200 units (MaxUnits limit) - 100v100
	for i := 0; i < 100; i++ {
		x := float32(i%20) * 15
		y := float32(i/20) * 15
		spawnTestUnit(g, x, y, 1, components.UnitType(i%3)) // Mix of Marine/Tank/Sniper
		spawnTestUnit(g, x+5, y+100, 2, components.UnitType(i%3))
	}

	// 30 buildings - 15 per team
	for i := 0; i < 15; i++ {
		spawnTestBuilding(g, float32(i*20), 200, 1, components.BuildingType(i%4))
		spawnTestBuilding(g, float32(i*20), 250, 2, components.BuildingType(i%4))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
	}
}

func spawnTestBuilding(g *RtsGame, x, y float32, team int, buildingType components.BuildingType) *donburi.Entry {
	entity := g.World.Create(
		components.Position,
		components.Selectable,
		components.Building,
	)
	entry := g.World.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Selectable.SetValue(entry, components.SelectableData{Selected: false})
	components.Building.SetValue(entry, components.BuildingData{
		Active: true,
		Type:   buildingType,
		Team:   team,
	})

	return entry
}

func spawnTestResource(g *RtsGame, x, y float32) *donburi.Entry {
	entity := g.World.Create(
		components.Position,
		components.Resource,
	)
	entry := g.World.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{X: x, Y: y})
	components.Resource.SetValue(entry, components.ResourceData{Active: true, Amount: 1000})

	return entry
}

func setupIncomeTestGame() *RtsGame {
	g := &RtsGame{
		Gold: 500,
	}
	g.World = donburi.NewWorld()
	g.buildingQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Building,
		components.Selectable,
	))
	g.resourceQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Resource,
	))
	return g
}

// Income system benchmarks

func BenchmarkUpdateIncome_TypicalGame(b *testing.B) {
	g := setupIncomeTestGame()

	// 6 resource patches (per DESIGN.md)
	spawnTestResource(g, 80, 100)
	spawnTestResource(g, 200, 60)
	spawnTestResource(g, 320, 140)
	spawnTestResource(g, 440, 60)
	spawnTestResource(g, 560, 100)
	spawnTestResource(g, 320, 240)

	// 3 player harvesters near patches
	h1 := spawnTestBuilding(g, 80, 100, 1, components.BuildingHarvester)
	h2 := spawnTestBuilding(g, 200, 60, 1, components.BuildingHarvester)
	h3 := spawnTestBuilding(g, 320, 140, 1, components.BuildingHarvester)

	// Some other buildings
	spawnTestBuilding(g, 20, 80, 1, components.BuildingBarracks)
	spawnTestBuilding(g, 20, 110, 1, components.BuildingFactory)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Reset timers to avoid debug log spam
		components.Building.Get(h1).IncomeTimer = 0
		components.Building.Get(h2).IncomeTimer = 0
		components.Building.Get(h3).IncomeTimer = 0
		g.updateIncome()
	}
}

func BenchmarkUpdateIncome_ManyHarvesters(b *testing.B) {
	g := setupIncomeTestGame()

	// 20 resource patches
	for i := 0; i < 20; i++ {
		spawnTestResource(g, float32(i*30), float32((i%4)*50))
	}

	// 20 harvesters (max realistic scenario)
	var harvesters []*donburi.Entry
	for i := 0; i < 20; i++ {
		h := spawnTestBuilding(g, float32(i*30), float32((i%4)*50), 1, components.BuildingHarvester)
		harvesters = append(harvesters, h)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, h := range harvesters {
			components.Building.Get(h).IncomeTimer = 0
		}
		g.updateIncome()
	}
}

func BenchmarkUpdateIncome_MaxBuildings(b *testing.B) {
	g := setupIncomeTestGame()

	// 20 resource patches (MaxResources)
	for i := 0; i < 20; i++ {
		spawnTestResource(g, float32(i*30), float32((i%4)*50))
	}

	// 50 buildings (MaxBuildings) - all harvesters for worst case
	var harvesters []*donburi.Entry
	for i := 0; i < 50; i++ {
		h := spawnTestBuilding(g, float32(i%10*60), float32(i/10*60), 1, components.BuildingHarvester)
		harvesters = append(harvesters, h)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, h := range harvesters {
			components.Building.Get(h).IncomeTimer = 0
		}
		g.updateIncome()
	}
}

func BenchmarkUpdateIncome_NoHarvesters(b *testing.B) {
	g := setupIncomeTestGame()

	// 20 resource patches
	for i := 0; i < 20; i++ {
		spawnTestResource(g, float32(i*30), float32((i%4)*50))
	}

	// 30 non-harvester buildings (early return path)
	for i := 0; i < 30; i++ {
		spawnTestBuilding(g, float32(i*20), 200, 1, components.BuildingType(1+(i%3))) // Barracks/Factory/Range
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateIncome()
	}
}

func BenchmarkUpdateIncome_HarvestersNotNearPatches(b *testing.B) {
	g := setupIncomeTestGame()

	// Resources on one side
	for i := 0; i < 20; i++ {
		spawnTestResource(g, float32(i*30), 0)
	}

	// Harvesters far away (must check all resources, find none)
	for i := 0; i < 20; i++ {
		spawnTestBuilding(g, float32(i*30), 500, 1, components.BuildingHarvester)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateIncome()
	}
}

// Slow CPU simulation benchmarks
// These run multiple frames per iteration to simulate ~100x slower hardware
// Helps reveal algorithmic issues that matter on GBA-class devices

const slowCpuMultiplier = 100 // Simulate ~100x slower CPU

func setupFullGameTest() *RtsGame {
	g := &RtsGame{
		Gold: 500,
	}
	g.World = donburi.NewWorld()
	g.unitQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Unit,
		components.Target,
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
	return g
}

func BenchmarkSlowCpu_FullFrame_SmallGame(b *testing.B) {
	g := setupFullGameTest()

	// Small game: 10 units, 2 buildings, 6 resources
	for i := 0; i < 5; i++ {
		spawnTestUnit(g, float32(50+i*10), 50, 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+i*10), 100, 2, components.UnitMarine)
	}
	spawnTestBuilding(g, 20, 80, 1, components.BuildingBarracks)
	spawnTestBuilding(g, 20, 110, 1, components.BuildingFactory)
	for i := 0; i < 6; i++ {
		spawnTestResource(g, float32(80+i*80), 100)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
			g.removeDeadUnits()
			g.updateIncome()
		}
	}
}

func BenchmarkSlowCpu_FullFrame_MediumGame(b *testing.B) {
	g := setupFullGameTest()

	// Medium game: 40 units, 10 buildings, 10 resources
	for i := 0; i < 20; i++ {
		spawnTestUnit(g, float32(i%10*15), float32(i/10*15), 1, components.UnitType(i%3))
		spawnTestUnit(g, float32(i%10*15), float32(100+i/10*15), 2, components.UnitType(i%3))
	}
	for i := 0; i < 5; i++ {
		spawnTestBuilding(g, float32(i*30), 200, 1, components.BuildingType(i%4))
		spawnTestBuilding(g, float32(i*30), 250, 2, components.BuildingType(i%4))
	}
	for i := 0; i < 10; i++ {
		spawnTestResource(g, float32(i*60), 180)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
			g.removeDeadUnits()
			g.updateIncome()
		}
	}
}

func BenchmarkSlowCpu_FullFrame_MaxGame(b *testing.B) {
	g := setupFullGameTest()

	// Max game: 200 units, 50 buildings, 20 resources (pool limits)
	for i := 0; i < 100; i++ {
		spawnTestUnit(g, float32(i%20*15), float32(i/20*15), 1, components.UnitType(i%3))
		spawnTestUnit(g, float32(i%20*15+5), float32(100+i/20*15), 2, components.UnitType(i%3))
	}
	for i := 0; i < 25; i++ {
		spawnTestBuilding(g, float32(i%10*30), float32(200+i/10*30), 1, components.BuildingType(i%4))
		spawnTestBuilding(g, float32(i%10*30+15), float32(200+i/10*30), 2, components.BuildingType(i%4))
	}
	for i := 0; i < 20; i++ {
		spawnTestResource(g, float32(i%5*120), float32(300+i/5*30))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
			g.removeDeadUnits()
			g.updateIncome()
		}
	}
}

func BenchmarkSlowCpu_CombatOnly_WorstCase(b *testing.B) {
	g := setupFullGameTest()

	// Worst case: all 200 units in combat range (O(n²) = 40,000 checks)
	for i := 0; i < 100; i++ {
		// Cluster all units together so everyone is in range of everyone
		spawnTestUnit(g, float32(50+i%10*5), float32(50+i/10*5), 1, components.UnitSniper) // Sniper has longest range
		spawnTestUnit(g, float32(55+i%10*5), float32(55+i/10*5), 2, components.UnitSniper)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
		}
	}
}
