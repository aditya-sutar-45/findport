package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
)

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		log.Fatalln("invalid number of arguments passed.")
		return
	}

	portString := args[0]
	port, err := strconv.Atoi(portString)
	if err != nil {
		log.Fatalf("error not a valid string: %v\n", err)
		return
	}

	if port < 1 || port > 65535 {
		log.Fatalf("error port number out of range: %d\n", port)
	}

	portArg := fmt.Sprintf(":%s", portString)
	cmd := exec.Command("lsof", "-i", portArg, "-sTCP:LISTEN")

	output, err := cmd.Output()
	if err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			fmt.Printf("no ports found listening on port: %d\n", port)
			return
		}
		log.Fatalf("error executing lsof command: %v", err)
		return
	}

	fmt.Println(string(output))
}
