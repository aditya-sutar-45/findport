// Package port
package port

import (
	"errors"
	"fmt"
	"os/exec"
	"os/user"
	"strings"
)

func Find(port int) ([]*Process, error) {
	portArg := fmt.Sprintf(":%d", port)
	cmd := exec.Command("lsof", "-i", portArg, "-sTCP:LISTEN", "-Fpcu", "-nP")

	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			if exitErr.ExitCode() == 1 {
				return nil, nil
			}
			return nil, fmt.Errorf("lsof exited with status: %d: %w", exitErr.ExitCode(), err)
		}
		return nil, fmt.Errorf("executing lsof command: %w", err)
	}

	processes, err := parseOutput(string(output))
	if err != nil {
		return nil, fmt.Errorf("parsing processes: %w", err)
	}

	return processes, nil
}

func parseOutput(output string) ([]*Process, error) {
	process := []*Process{}
	i := -1

	// p78643
	// cpython3
	// u1001
	// p78674
	// cpython3
	// u1001

	for line := range strings.Lines(output) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}

		switch line[0] {
		case 'p':
			p := &Process{PID: strings.Clone(line[1:])}
			process = append(process, p)
			i += 1
		case 'c':
			process[i].Name = strings.Clone(line[1:])
		case 'u':
			uid := line[1:]

			user, err := user.LookupId(uid)
			if err != nil {
				return nil, fmt.Errorf("looking up user id: %s, err: %w", uid, err)
			}

			process[i].User = user.Name
		default:
			return nil, fmt.Errorf("invalid character at line: %s, char: %c", line, line[0])
		}

	}

	return process, nil
}
