package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Fprint(os.Stdout, "> ")
	for scanner.Scan() {
		ln := scanner.Text()
		execute(ln)

		// fmt.Print("> ")
		fmt.Fprint(os.Stdout, "> ")
	}

}

func execute(ln string) {
	parts := strings.Split(ln, " ")

	if isInternal(parts[0]) {
		runInternal(parts)
	} else {
		runExternal(parts)
	}
}

type commands []string

var internalCommands commands = commands{
	"exit",
	"echo",
}

func isInternal(cmd string) bool {
	return slices.Contains(internalCommands, cmd)
}

func runInternal(parts []string) {
	switch cmd := parts[0]; cmd {
	case "exit":
		fmt.Fprint(os.Stdout, "Exiting shell.")
		var exitCode int
		var err error

		if len(parts) > 1 {
			exitCode, err = strconv.Atoi(parts[1])

			if err != nil {
				showError("Invalid exit code", parts[1])
			}
		} else {
			exitCode = 0
		}

		os.Exit(exitCode)

	case "echo":
		fmt.Println(strings.Join(parts[1:], " "))
	}
}

func runExternal(parts []string) {
	cmd := exec.Command(parts[0], parts[1:]...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Fprint(os.Stderr, "Error:", err)
	}
}

func showError(msg ...string) {
	fmt.Fprint(os.Stdout, strings.Join(msg, " "))
}
