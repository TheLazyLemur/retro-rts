package netcmd

// Command types
const (
	CmdSelect      = "select"
	CmdBoxSelect   = "box_select"
	CmdMove        = "move"
	CmdCycleGroup  = "cycle_group"
	CmdAssignGroup = "assign_group"
	CmdSelectGroup = "select_group"
	CmdRally       = "rally"
	CmdBuild       = "build"
	CmdProduce     = "produce"
	CmdTeamAssign  = "team_assign"
)

type Command struct {
	Type string         `json:"type"`
	Data map[string]any `json:"data,omitempty"`
}

var (
	playerID  string
	localTeam int = 1 // Default to team 1 for single-player
)

func SetPlayerID(id string) {
	playerID = id
}

func SetLocalTeam(team int) {
	localTeam = team
}

func GetLocalTeam() int {
	return localTeam
}

func send(cmd Command) {
	if conn == nil {
		// No server - execute locally (single-player mode)
		ExecuteLocally(cmd)
		return
	}
	pkt := Packet{Type: "input", PlayerID: playerID, Cmd: cmd}
	sendPacket(pkt)
}

func Select(x, y float32) {
	send(Command{
		Type: CmdSelect,
		Data: map[string]any{"x": x, "y": y},
	})
}

func BoxSelect(x1, y1, x2, y2 float32) {
	send(Command{
		Type: CmdBoxSelect,
		Data: map[string]any{"x1": x1, "y1": y1, "x2": x2, "y2": y2},
	})
}

func Move(x, y float32, unitIds []int) {
	send(Command{
		Type: CmdMove,
		Data: map[string]any{"x": x, "y": y, "units": unitIds},
	})
}

func CycleGroup() {
	send(Command{Type: CmdCycleGroup})
}

func AssignGroup(group int) {
	send(Command{
		Type: CmdAssignGroup,
		Data: map[string]any{"group": group},
	})
}

func SelectGroup(group int) {
	send(Command{
		Type: CmdSelectGroup,
		Data: map[string]any{"group": group},
	})
}

func Rally(x, y float32) {
	send(Command{
		Type: CmdRally,
		Data: map[string]any{"x": x, "y": y},
	})
}

func Build(buildingType int, x, y float32, cost int) {
	send(Command{
		Type: CmdBuild,
		Data: map[string]any{"building_type": buildingType, "x": x, "y": y, "cost": cost, "team": localTeam},
	})
}

func Produce(unitType int, cost int, bx, by float32) {
	send(Command{
		Type: CmdProduce,
		Data: map[string]any{"unit_type": unitType, "cost": cost, "bx": bx, "by": by, "team": localTeam},
	})
}
