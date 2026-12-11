package port

import (
	"fmt"
	"os"
)

type Process struct {
	PID  int
	Name string
	User string
}

func (p *Process) Kill() error {
	process, err := os.FindProcess(p.PID)
	if err != nil {
		return fmt.Errorf("failed to find the process: %w", err)
	}

	err = process.Kill()
	if err != nil {
		return fmt.Errorf("killing the process: %w", err)
	}

	return nil
}
