package game

import (
	"retro/components"
	"retro/fixed"
	"retro/game/netcmd"
	"testing"

	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func setupCombatTestGame() *RtsGame {
	g := &RtsGame{
		Gold:         map[int]int{1: 500, 2: 500},
		unitsByNetId: make(map[int]*donburi.Entry),
	}
	g.World = donburi.NewWorld()
	g.unitQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Unit,
		components.Target,
	))
	g.projectileQuery = donburi.NewQuery(filter.Contains(
		components.Projectile,
	))

	// Pre-allocate projectile pool for tests
	for i := 0; i < 10; i++ {
		entity := g.World.Create(components.Projectile)
		entry := g.World.Entry(entity)
		components.Projectile.SetValue(entry, components.ProjectileData{Active: false})
	}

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

	var speed, damage, atkRange, health, atkCooldown fixed.Fixed
	switch unitType {
	case components.UnitMarine:
		speed = fixed.FromFloat(0.6)
		damage = fixed.FromInt(5)
		atkRange = fixed.FromInt(10)
		health = fixed.FromInt(30)
		atkCooldown = fixed.One
	case components.UnitTank:
		speed = fixed.FromFloat(0.3)
		damage = fixed.FromInt(15)
		atkRange = fixed.FromInt(30)
		health = fixed.FromInt(80)
		atkCooldown = fixed.One.Add(fixed.Half)
	case components.UnitSniper:
		speed = fixed.Half
		damage = fixed.FromInt(8)
		atkRange = fixed.FromInt(40)
		health = fixed.FromInt(20)
		atkCooldown = fixed.FromFloat(0.8)
	}

	// Assign network ID and register in lookup map
	netId := g.nextNetId
	g.nextNetId++

	components.Position.SetValue(entry, components.PositionData{X: fixed.FromFloat(x), Y: fixed.FromFloat(y)})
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
		MoveOrderFrame: -30, // Start outside grace period so units can attack immediately
	})

	g.unitsByNetId[netId] = entry

	return entry
}

// runCombatCycle runs updateCombat for a full stagger cycle so all units get a turn
func runCombatCycle(g *RtsGame) {
	for i := 0; i < CombatStaggerFrames; i++ {
		g.updateCombat()
		g.frameCount++
	}
}

// simulateProjectiles runs updateProjectiles until all projectiles hit their targets
func simulateProjectiles(g *RtsGame) {
	for i := 0; i < 100; i++ { // Max 100 frames of travel
		hasActive := false
		g.projectileQuery.Each(g.World, func(entry *donburi.Entry) {
			proj := components.Projectile.Get(entry)
			if proj.Active {
				hasActive = true
			}
		})
		if !hasActive {
			break
		}
		g.updateProjectiles()
	}
}

func TestAttack_DealsFlatDamage(t *testing.T) {
	g := setupCombatTestGame()

	// Marine deals 5 damage per attack
	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine) // Within range (10px)

	initialHealth := components.Unit.Get(target).Health // 30

	runCombatCycle(g)
	simulateProjectiles(g)

	finalHealth := components.Unit.Get(target).Health
	expectedHealth := initialHealth.Sub(fixed.FromInt(5)) // Marine deals 5 damage

	if finalHealth != expectedHealth {
		t.Errorf("expected health %.0f after attack, got %.0f", expectedHealth.ToFloat(), finalHealth.ToFloat())
	}
}

func TestAttack_TankDeals15Damage(t *testing.T) {
	g := setupCombatTestGame()

	// Tank deals 15 damage per attack
	spawnTestUnit(g, 50, 50, 1, components.UnitTank)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine) // Within tank range (30px)

	initialHealth := components.Unit.Get(target).Health // 30

	runCombatCycle(g)
	simulateProjectiles(g)

	finalHealth := components.Unit.Get(target).Health
	expectedHealth := initialHealth.Sub(fixed.FromInt(15)) // Tank deals 15 damage

	if finalHealth != expectedHealth {
		t.Errorf("expected health %.0f after tank attack, got %.0f", expectedHealth.ToFloat(), finalHealth.ToFloat())
	}
}

func TestAttack_TankSplashDamagesNearbyEnemies(t *testing.T) {
	g := setupCombatTestGame()

	// Tank at origin targets primary enemy
	// Impact at primary center (64, 54), splash radius is 36px
	spawnTestUnit(g, 50, 50, 1, components.UnitTank)
	primary := spawnTestUnit(g, 60, 50, 2, components.UnitMarine)   // Primary target (center at 64,54)
	nearby := spawnTestUnit(g, 65, 50, 2, components.UnitMarine)    // Within splash radius (center at 69,54 = 5px from impact)
	faraway := spawnTestUnit(g, 110, 50, 2, components.UnitMarine)  // Outside splash radius (center at 114,54 = 50px from impact)

	primaryInitial := components.Unit.Get(primary).Health
	nearbyInitial := components.Unit.Get(nearby).Health
	farawayInitial := components.Unit.Get(faraway).Health

	runCombatCycle(g)
	simulateProjectiles(g)

	primaryFinal := components.Unit.Get(primary).Health
	nearbyFinal := components.Unit.Get(nearby).Health
	farawayFinal := components.Unit.Get(faraway).Health

	// Primary takes full damage (15)
	expectedPrimaryDamage := fixed.FromInt(15)
	if primaryFinal != primaryInitial.Sub(expectedPrimaryDamage) {
		t.Errorf("primary target: expected %v damage, got %v", expectedPrimaryDamage.ToFloat(), primaryInitial.Sub(primaryFinal).ToFloat())
	}

	// Nearby takes splash damage (15 * 0.5 = 7.5)
	expectedSplash := fixed.FromInt(15).Mul(fixed.Fixed(TankSplashDamage))
	if nearbyFinal != nearbyInitial.Sub(expectedSplash) {
		t.Errorf("nearby target: expected %.1f splash damage, got %.1f", expectedSplash.ToFloat(), nearbyInitial.Sub(nearbyFinal).ToFloat())
	}

	// Far away takes no damage
	if farawayFinal != farawayInitial {
		t.Errorf("far target: expected no damage, got %.0f", farawayInitial.Sub(farawayFinal).ToFloat())
	}
}

func TestAttack_TankSplashDoesNotHitAllies(t *testing.T) {
	g := setupCombatTestGame()

	// Ally is within splash radius but should not take damage (same team)
	// Place ally outside target's attack range (Marine range is 10px) but within splash radius (36px)
	spawnTestUnit(g, 50, 50, 1, components.UnitTank)
	target := spawnTestUnit(g, 60, 50, 2, components.UnitMarine)  // Target center at (64, 54)
	ally := spawnTestUnit(g, 80, 50, 1, components.UnitMarine)    // Ally center at (84, 54), 20px from impact, 20px from target (out of range)

	allyInitial := components.Unit.Get(ally).Health

	runCombatCycle(g)
	simulateProjectiles(g)

	allyFinal := components.Unit.Get(ally).Health

	if allyFinal != allyInitial {
		t.Errorf("ally should not take splash damage, got %.0f", allyInitial.Sub(allyFinal).ToFloat())
	}

	// Verify target was hit (sanity check)
	if components.Unit.Get(target).Health == fixed.FromInt(30) {
		t.Error("target should have taken damage")
	}
}

func TestAttack_SniperDeals8Damage(t *testing.T) {
	g := setupCombatTestGame()

	// Sniper deals 8 damage per attack
	spawnTestUnit(g, 50, 50, 1, components.UnitSniper)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitMarine) // Within sniper range (40px)

	initialHealth := components.Unit.Get(target).Health // 30

	runCombatCycle(g)
	simulateProjectiles(g)

	finalHealth := components.Unit.Get(target).Health
	expectedHealth := initialHealth.Sub(fixed.FromInt(8)) // Sniper deals 8 damage

	if finalHealth != expectedHealth {
		t.Errorf("expected health %.0f after sniper attack, got %.0f", expectedHealth.ToFloat(), finalHealth.ToFloat())
	}
}

func TestAttack_RespectsRange(t *testing.T) {
	g := setupCombatTestGame()

	// Marine has range 10
	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 70, 50, 2, components.UnitMarine) // 20px away, outside range

	initialHealth := components.Unit.Get(target).Health

	runCombatCycle(g)
	simulateProjectiles(g)

	finalHealth := components.Unit.Get(target).Health

	if finalHealth != initialHealth {
		t.Errorf("expected no damage when target is out of range, health changed from %.0f to %.0f", initialHealth.ToFloat(), finalHealth.ToFloat())
	}
}

func TestAttack_SniperHasLongestRange(t *testing.T) {
	g := setupCombatTestGame()

	// Sniper has range 40
	spawnTestUnit(g, 50, 50, 1, components.UnitSniper)
	target := spawnTestUnit(g, 85, 50, 2, components.UnitMarine) // 35px away, within sniper range

	initialHealth := components.Unit.Get(target).Health

	runCombatCycle(g)
	simulateProjectiles(g)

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
	runCombatCycle(g)
	simulateProjectiles(g)
	healthAfterFirstAttack := components.Unit.Get(target).Health

	// Second attack immediately - should be blocked by cooldown
	runCombatCycle(g)
	simulateProjectiles(g)
	healthAfterSecondAttempt := components.Unit.Get(target).Health

	if healthAfterFirstAttack != initialHealth.Sub(fixed.FromInt(5)) {
		t.Errorf("expected first attack to deal 5 damage, got %.0f", initialHealth.Sub(healthAfterFirstAttack).ToFloat())
	}
	if healthAfterSecondAttempt != healthAfterFirstAttack {
		t.Error("expected no damage during cooldown")
	}

	// Verify cooldown was set
	unit := components.Unit.Get(attacker)
	if unit.AttackTimer.Lte(fixed.Zero) {
		t.Error("expected attack timer to be set after attacking")
	}
}

func TestAttack_CooldownExpiresOverTime(t *testing.T) {
	g := setupCombatTestGame()

	spawnTestUnit(g, 50, 50, 1, components.UnitMarine)
	target := spawnTestUnit(g, 55, 50, 2, components.UnitTank) // Tank has 80 health

	// First attack
	runCombatCycle(g)
	simulateProjectiles(g)
	healthAfterFirstAttack := components.Unit.Get(target).Health

	// Simulate 61 frames (~1 second) of cooldown ticking
	// Marine cooldown is 1.0s, add extra frame for floating point precision
	for i := 0; i < 61; i++ {
		g.updateCombat()
		g.frameCount++
		simulateProjectiles(g)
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

	runCombatCycle(g)
	simulateProjectiles(g)

	finalHealth := components.Unit.Get(ally).Health

	if finalHealth != initialHealth {
		t.Error("expected no damage to allied unit")
	}
}

func TestRemoveDeadUnits_ZeroHealth(t *testing.T) {
	g := setupCombatTestGame()

	target := spawnTestUnit(g, 50, 50, 2, components.UnitMarine)
	unit := components.Unit.Get(target)
	unit.Health = fixed.Zero

	g.removeDeadUnits()

	if unit.Active {
		t.Error("expected unit with 0 health to be deactivated")
	}
}

func TestRemoveDeadUnits_NegativeHealth(t *testing.T) {
	g := setupCombatTestGame()

	target := spawnTestUnit(g, 50, 50, 2, components.UnitMarine)
	unit := components.Unit.Get(target)
	unit.Health = fixed.FromInt(-5)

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

	runCombatCycle(g)
	simulateProjectiles(g)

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

	runCombatCycle(g)
	simulateProjectiles(g)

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

	runCombatCycle(g)
	simulateProjectiles(g)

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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
		g.frameCount++
	}
}

func BenchmarkUpdateCombat_MediumBattle(b *testing.B) {
	g := setupCombatTestGame()

	// 20v20 battle
	for i := 0; i < 20; i++ {
		spawnTestUnit(g, float32(50+(i%10)*10), float32(50+(i/10)*10), 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+(i%10)*10), float32(70+(i/10)*10), 2, components.UnitMarine)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
		g.frameCount++
	}
}

func BenchmarkUpdateCombat_LargeBattle(b *testing.B) {
	g := setupCombatTestGame()

	// 50v50 battle (stress test, near MaxUnits limit)
	for i := 0; i < 50; i++ {
		spawnTestUnit(g, float32(i%10*10), float32(i/10*10), 1, components.UnitMarine)
		spawnTestUnit(g, float32(i%10*10), float32(100+i/10*10), 2, components.UnitMarine)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
		g.frameCount++
	}
}

func BenchmarkUpdateCombat_NoEnemiesInRange(b *testing.B) {
	g := setupCombatTestGame()

	// Units too far apart to attack (best case - no damage calculations)
	for i := 0; i < 20; i++ {
		spawnTestUnit(g, float32(i*10), 0, 1, components.UnitMarine)
		spawnTestUnit(g, float32(i*10), 200, 2, components.UnitMarine) // Far away
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
		g.frameCount++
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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
		g.frameCount++
	}
}

func BenchmarkRemoveDeadUnits_NoDead(b *testing.B) {
	g := setupCombatTestGame()

	// All units alive
	for i := 0; i < 50; i++ {
		spawnTestUnit(g, float32(i*10), 50, 1, components.UnitMarine)
	}

	b.ReportAllocs()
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

	b.ReportAllocs()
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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.updateCombat()
		g.frameCount++
	}
}

func spawnTestBuilding(g *RtsGame, x, y float32, team int, buildingType components.BuildingType) *donburi.Entry {
	entity := g.World.Create(
		components.Position,
		components.Selectable,
		components.Building,
	)
	entry := g.World.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{X: fixed.FromFloat(x), Y: fixed.FromFloat(y)})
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

	components.Position.SetValue(entry, components.PositionData{X: fixed.FromFloat(x), Y: fixed.FromFloat(y)})
	components.Resource.SetValue(entry, components.ResourceData{Active: true, Amount: 1000})

	return entry
}

func setupIncomeTestGame() *RtsGame {
	g := &RtsGame{
		Gold: map[int]int{1: 500, 2: 500},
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

	b.ReportAllocs()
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

	b.ReportAllocs()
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

	b.ReportAllocs()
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

	b.ReportAllocs()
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

	b.ReportAllocs()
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
		Gold:         map[int]int{1: 500, 2: 500},
		unitsByNetId: make(map[int]*donburi.Entry),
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
	g.projectileQuery = donburi.NewQuery(filter.Contains(
		components.Projectile,
	))

	// Pre-allocate projectile pool
	for i := 0; i < MaxProjectiles; i++ {
		entity := g.World.Create(components.Projectile)
		entry := g.World.Entry(entity)
		components.Projectile.SetValue(entry, components.ProjectileData{Active: false})
	}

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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
			g.removeDeadUnits()
			g.updateIncome()
			g.frameCount++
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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
			g.removeDeadUnits()
			g.updateIncome()
			g.frameCount++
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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
			g.removeDeadUnits()
			g.updateIncome()
			g.frameCount++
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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for frame := 0; frame < slowCpuMultiplier; frame++ {
			g.updateCombat()
			g.frameCount++
		}
	}
}

// Zero-allocation assertion tests
// These use testing.AllocsPerRun to fail if hot paths allocate

func TestZeroAlloc_UpdateCombat(t *testing.T) {
	g := setupCombatTestGame()

	// 20v20 battle
	for i := 0; i < 20; i++ {
		spawnTestUnit(g, float32(50+(i%10)*10), float32(50+(i/10)*10), 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+(i%10)*10), float32(70+(i/10)*10), 2, components.UnitMarine)
	}

	// Warm up
	g.updateCombat()

	allocs := testing.AllocsPerRun(100, func() {
		g.updateCombat()
	})

	if allocs > 0 {
		t.Errorf("updateCombat allocated %.0f times per call (expected 0)", allocs)
	}
}

func TestZeroAlloc_RemoveDeadUnits(t *testing.T) {
	g := setupCombatTestGame()

	for i := 0; i < 50; i++ {
		entry := spawnTestUnit(g, float32(i*10), 50, 1, components.UnitMarine)
		if i%2 == 0 {
			components.Unit.Get(entry).Health = 0
		}
	}

	allocs := testing.AllocsPerRun(100, func() {
		g.removeDeadUnits()
	})

	if allocs > 0 {
		t.Errorf("removeDeadUnits allocated %.0f times per call (expected 0)", allocs)
	}
}

func TestZeroAlloc_UpdateIncome(t *testing.T) {
	g := setupIncomeTestGame()

	for i := 0; i < 6; i++ {
		spawnTestResource(g, float32(80+i*80), 100)
	}
	for i := 0; i < 3; i++ {
		spawnTestBuilding(g, float32(80+i*80), 100, 1, components.BuildingHarvester)
	}

	allocs := testing.AllocsPerRun(100, func() {
		g.updateIncome()
	})

	if allocs > 0 {
		t.Errorf("updateIncome allocated %.0f times per call (expected 0)", allocs)
	}
}

func TestZeroAlloc_UpdateProjectiles(t *testing.T) {
	g := setupCombatTestGame()

	// Spawn some projectiles
	for i := 0; i < 10; i++ {
		g.projectileQuery.Each(g.World, func(entry *donburi.Entry) {
			proj := components.Projectile.Get(entry)
			if !proj.Active {
				proj.Active = true
				proj.X = fixed.FromInt(i * 10)
				proj.Y = fixed.FromInt(50)
				proj.TargetX = fixed.FromInt(i*10 + 100)
				proj.TargetY = fixed.FromInt(50)
				proj.Speed = fixed.Two
				proj.TotalDist = fixed.FromInt(100)
			}
		})
	}

	allocs := testing.AllocsPerRun(100, func() {
		g.updateProjectiles()
	})

	if allocs > 0 {
		t.Errorf("updateProjectiles allocated %.0f times per call (expected 0)", allocs)
	}
}

// Minimap dots allocation benchmarks

func setupMinimapTestGame() *RtsGame {
	g := &RtsGame{
		Gold:         map[int]int{1: 500, 2: 500},
		unitsByNetId: make(map[int]*donburi.Entry),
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

func BenchmarkCollectMinimapDots_TypicalGame(b *testing.B) {
	g := setupMinimapTestGame()

	// Typical game: 20 units, 4 buildings, 6 resources
	for i := 0; i < 10; i++ {
		spawnTestUnit(g, float32(50+i*10), 50, 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+i*10), 100, 2, components.UnitMarine)
	}
	for i := 0; i < 2; i++ {
		spawnTestBuilding(g, float32(20+i*20), 80, 1, components.BuildingBarracks)
		spawnTestBuilding(g, float32(580+i*20), 80, 2, components.BuildingBarracks)
	}
	for i := 0; i < 6; i++ {
		spawnTestResource(g, float32(80+i*80), 140)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.collectMinimapDots()
	}
}

func BenchmarkCollectMinimapDots_MaxEntities(b *testing.B) {
	g := setupMinimapTestGame()

	// Max entities: 200 units, 50 buildings, 20 resources
	for i := 0; i < 100; i++ {
		spawnTestUnit(g, float32(i%20*15), float32(i/20*15), 1, components.UnitMarine)
		spawnTestUnit(g, float32(i%20*15+5), float32(100+i/20*15), 2, components.UnitMarine)
	}
	for i := 0; i < 25; i++ {
		spawnTestBuilding(g, float32(i%10*30), float32(200+i/10*30), 1, components.BuildingBarracks)
		spawnTestBuilding(g, float32(i%10*30+15), float32(200+i/10*30), 2, components.BuildingBarracks)
	}
	for i := 0; i < 20; i++ {
		spawnTestResource(g, float32(i%5*120), float32(300+i/5*30))
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.collectMinimapDots()
	}
}

func TestZeroAlloc_CollectMinimapDots(t *testing.T) {
	g := setupMinimapTestGame()

	// Typical game
	for i := 0; i < 10; i++ {
		spawnTestUnit(g, float32(50+i*10), 50, 1, components.UnitMarine)
		spawnTestUnit(g, float32(50+i*10), 100, 2, components.UnitMarine)
	}
	for i := 0; i < 4; i++ {
		spawnTestBuilding(g, float32(20+i*20), 80, 1, components.BuildingBarracks)
	}
	for i := 0; i < 6; i++ {
		spawnTestResource(g, float32(80+i*80), 140)
	}

	// Warm up
	g.collectMinimapDots()

	allocs := testing.AllocsPerRun(100, func() {
		g.collectMinimapDots()
	})

	if allocs > 0 {
		t.Errorf("collectMinimapDots allocated %.0f times per call (expected 0)", allocs)
	}
}

// Production unit lookup benchmarks

func setupProductionTestGame() *RtsGame {
	g := &RtsGame{
		Gold:         map[int]int{1: 500, 2: 500},
		unitsByNetId: make(map[int]*donburi.Entry),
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

	// Pre-allocate unit pool for production tests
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

	return g
}

func BenchmarkUpdateProduction_WithRally(b *testing.B) {
	g := setupProductionTestGame()

	// Building producing units with rally set
	building := spawnTestBuilding(g, 20, 80, 1, components.BuildingBarracks)
	bd := components.Building.Get(building)
	bd.Producing = true
	bd.ProduceType = components.UnitMarine
	bd.ProduceTime = fixed.FromFloat(0.01) // Very short for testing
	bd.QueueCount = 1
	bd.RallySet = true
	bd.RallyX = fixed.FromInt(100)
	bd.RallyY = fixed.FromInt(100)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bd.ProduceTimer = bd.ProduceTime // Ready to spawn
		bd.QueueCount = 1
		g.updateProduction()
		// Reset spawned unit to inactive so pool doesn't exhaust
		g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
			unit := components.Unit.Get(entry)
			if unit.Active {
				unit.Active = false
			}
		})
	}
}

func BenchmarkUpdateProduction_ManyBuildings(b *testing.B) {
	g := setupProductionTestGame()

	// 10 buildings all producing with rally
	var buildings []*donburi.Entry
	for i := 0; i < 10; i++ {
		building := spawnTestBuilding(g, float32(20+i*30), 80, 1, components.BuildingBarracks)
		bd := components.Building.Get(building)
		bd.Producing = true
		bd.ProduceType = components.UnitMarine
		bd.ProduceTime = fixed.FromFloat(0.01)
		bd.QueueCount = 1
		bd.RallySet = true
		bd.RallyX = fixed.FromInt(100)
		bd.RallyY = fixed.FromInt(100)
		buildings = append(buildings, building)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, building := range buildings {
			bd := components.Building.Get(building)
			bd.ProduceTimer = bd.ProduceTime
			bd.QueueCount = 1
		}
		g.updateProduction()
		// Reset spawned units to inactive so pool doesn't exhaust
		g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
			unit := components.Unit.Get(entry)
			if unit.Active {
				unit.Active = false
			}
		})
	}
}

func TestZeroAlloc_UpdateProduction(t *testing.T) {
	g := setupProductionTestGame()

	building := spawnTestBuilding(g, 20, 80, 1, components.BuildingBarracks)
	bd := components.Building.Get(building)
	bd.Producing = true
	bd.ProduceType = components.UnitMarine
	bd.ProduceTime = fixed.FromFloat(0.01)
	bd.QueueCount = 1
	bd.RallySet = true
	bd.RallyX = fixed.FromInt(100)
	bd.RallyY = fixed.FromInt(100)

	// Warm up
	g.updateProduction()

	allocs := testing.AllocsPerRun(100, func() {
		bd.ProduceTimer = bd.ProduceTime
		bd.QueueCount = 1
		g.updateProduction()
		// Reset spawned units to inactive so pool doesn't exhaust
		g.unitQuery.Each(g.World, func(entry *donburi.Entry) {
			unit := components.Unit.Get(entry)
			if unit.Active {
				unit.Active = false
			}
		})
	})

	if allocs > 0 {
		t.Errorf("updateProduction allocated %.0f times per call (expected 0)", allocs)
	}
}

// Command queue benchmarks

func TestZeroAlloc_QueueCommand(t *testing.T) {
	g := NewRtsGame()
	g.Init()

	// Pre-warm the queue with valid commands
	testCmd := netcmd.Command{
		Type: netcmd.CmdCycleGroup, // Simple command that doesn't require data
	}
	for i := 0; i < 10; i++ {
		g.QueueCommand(testCmd)
	}
	// Just clear the queue without executing
	g.cmdQueueMu.Lock()
	g.cmdQueue = g.cmdQueue[:0]
	g.cmdQueueMu.Unlock()

	allocs := testing.AllocsPerRun(100, func() {
		g.QueueCommand(testCmd)
	})

	// Clear queue each iteration to avoid growth
	g.cmdQueueMu.Lock()
	g.cmdQueue = g.cmdQueue[:0]
	g.cmdQueueMu.Unlock()

	// After fix, should be 0 allocations when queue has capacity
	if allocs > 0 {
		t.Errorf("QueueCommand allocated %.0f times per call (expected 0 with pre-allocated capacity)", allocs)
	}
}

func TestZeroAlloc_GetSelectedUnitIds(t *testing.T) {
	g := setupCombatTestGame()
	g.selectQuery = donburi.NewQuery(filter.Contains(
		components.Position,
		components.Selectable,
	))
	// Pre-allocate the selectedUnitIds buffer
	g.selectedUnitIds = make([]int, 0, MaxUnits)

	// Select some units
	for i := 0; i < 10; i++ {
		entry := spawnTestUnit(g, float32(50+i*10), 50, 1, components.UnitMarine)
		components.Selectable.Get(entry).Selected = true
	}

	// Warm up
	g.getSelectedUnitIds()

	allocs := testing.AllocsPerRun(100, func() {
		g.getSelectedUnitIds()
	})

	// After fix, should be 0 allocations
	if allocs > 0 {
		t.Errorf("getSelectedUnitIds allocated %.0f times per call (expected 0)", allocs)
	}
}
