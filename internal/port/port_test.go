package port

import (
	"fmt"
	"os/user"
	"testing"
)

func TestParseOutput(t *testing.T) {
	input := "p78643\ncpython3\nu1001\np78674\ncpython3\nu1001\n"

	uid := "1001"
	user, err := user.LookupId(uid)
	if err != nil {
		t.Fatalf("looking up user id: %s, err: %v", uid, err)
		return
	}

	expected := []*Process{
		{
			PID:  "78643",
			Name: "python3",
			User: user.Name,
		},
		{
			PID:  "78674",
			Name: "python3",
			User: user.Name,
		},
	}

	processes, err := parseOutput(input)
	if err != nil {
		t.Fatalf("parsing output: %v", err)
		return
	}

	if len(processes) != len(expected) {
		printProcesses(processes)
		t.Fatalf("lenght of number of process missmatch, expected: %d; got: %d", len(expected), len(processes))
	}

	for i, e := range expected {
		if e.PID != processes[i].PID ||
			e.Name != processes[i].Name ||
			e.User != processes[i].User {
			printProcesses(processes)
			t.Fatalf("expected: %v; got: %v", e, processes[i])
		}
	}
}

func TestEmptyParseOutput(t *testing.T) {
	input := "\n"
	expected := []*Process{}

	processes, err := parseOutput(input)
	if err != nil {
		t.Fatalf("parsing output: %v", err)
		return
	}

	if len(processes) != len(expected) {
		printProcesses(processes)
		t.Fatalf("lenght of number of process missmatch, expected: %d; got: %d", len(expected), len(processes))
	}
}

func printProcesses(processes []*Process) {
	for i, p := range processes {
		fmt.Printf("process: %d, fields: %v\n", i+1, *p)
	}
}
