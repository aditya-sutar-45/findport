package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/aditya-sutar-45/findport/internal/port"
	"github.com/aditya-sutar-45/findport/internal/ui"
)

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		log.Fatalln("invalid number of arguments passed.")
		return
	}

	portString := args[0]
	portInt, err := strconv.Atoi(portString)
	if err != nil {
		log.Fatalf("error not a valid string: %v\n", err)
		return
	}

	if portInt < 1 || portInt > 65535 {
		log.Fatalf("error port number out of range: %d\n", portInt)
	}

	processes, err := port.Find(portInt)
	if err != nil {
		log.Fatalln("error: ", err)
		return
	}

	if len(processes) == 0 {
		fmt.Printf("no processes running on port: %d\n", portInt)
		return
	}

	m := ui.NewModel(processes)
	model, err := tea.NewProgram(m).Run()
	if err != nil {
		log.Fatalf("error creating tea model: %v\n", err)
	}

	processModel := model.(*ui.ProcessesModel)

	if processModel.IsConfirmed() {
		p, err := processModel.SelectedProcess()
		if err != nil {
			log.Fatalf("getting selected process: %v\n", err)
			return
		}

		err = p.Kill()
		if err != nil {
			log.Fatalf("killing process: %v\n", err)
			return
		}
		fmt.Printf("successfully killsed process: %d\n", p.PID)
	}
}
