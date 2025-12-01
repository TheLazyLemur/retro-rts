package netcmd

// CommandExecutor is set by the game to handle incoming commands
var CommandExecutor func(cmd Command)

// ExecuteLocally runs a command through the executor
// Called when server echoes command back to client
func ExecuteLocally(cmd Command) {
	if CommandExecutor != nil {
		CommandExecutor(cmd)
	}
}
