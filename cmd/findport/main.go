package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/aditya-sutar-45/findport/internal/port"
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

	for i, p := range processes {
		fmt.Printf("no: %d, process: %v\n", i+1, *p)
	}
}
