package main

import (
	"github.com/popey17/devkit/internal/check"
	"github.com/popey17/devkit/internal/git"
	"github.com/popey17/devkit/internal/net"
	"github.com/popey17/devkit/internal/port"
	"github.com/popey17/devkit/internal/project"
	"fmt"
	"os"
)

func hello(name, role, language string) {
	fmt.Println(`========================
	DEVKIT
========================`)
	fmt.Println()
	fmt.Printf("Hello, %s!\n\nDeveloper: %s\nLanguage: %s\n\n", name, role, language)
	fmt.Println("Let's build something!")
}

func main() {
	args := os.Args
	name := "Leo"

	role := "Software Engineer"
	language := "Go"
	command := "hello"

	if len(args) >= 2 {
		command = args[1]
	}

	switch command {
	case "hello":
		if len(args) >= 3 {
			name = args[2]
		}
		hello(name, role, language)
	case "project":
		root := "."
		if len(args) >= 3 {
			root = args[2]
		}
		project.PrintProjectInfo(root)
	case "help":
		fmt.Println("Usage:\ngo run . help\ngo run . hello\ngo run . hello <name>\ngo run . project\ngo run . git\ngo run . port <port>\ngo run . net\ngo run . check")
	case "git":
		root := "."
		if len(args) >= 3 {
			root = args[2]
		}
		git.PrintGit(root)
	case "check":
		check.CheckOs()
	case "port":
		port.CheckPort()
	case "net":
		net.CheckNet()
	default:
		fmt.Printf("Unknown command: %s\n", command)
	}
}
