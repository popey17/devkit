package check

import (
	"github.com/popey17/devkit/internal/net"
	"fmt"
	"os/exec"
	"strings"
)

type checkMethod interface {
	checkMethod() checkResult
}

type checkResult struct {
	name   string
	status bool
	detail string
}

type binCheck struct {
	Name string
	Bin  string
	Arg  []string
}

type netCheck struct {
}

func (b binCheck) checkMethod() checkResult {
	version, err := exec.Command(b.Bin, b.Arg...).Output()
	if err != nil {
		return checkResult{name: b.Name, status: false, detail: ""}
	} else {
		return checkResult{name: b.Name, status: true, detail: strings.TrimSpace(string(version))}
	}
}

func (n netCheck) checkMethod() checkResult {
	netRes, _ := net.CallNet()
	if netRes {
		return checkResult{name: "net", status: true, detail: "connected"}

	} else {
		return checkResult{name: "net", status: false, detail: "error"}
	}
}

func CheckOs() {
	checks := []checkMethod{
		binCheck{"Node", "node", []string{"--version"}},
		binCheck{"Git", "git", []string{"--version"}},
		binCheck{"Go", "go", []string{"version"}},
		binCheck{"Docker", "docker", []string{"--version"}},
		netCheck{},
	}

	ch := make(chan checkResult)

	for _, item := range checks {
		go func(c checkMethod) {
			ch <- c.checkMethod()
		}(item)
	}

	for range len(checks) {
		result := <-ch

		if result.status {
			fmt.Printf("o %-10s %s\n", result.name, result.detail)
		} else {
			fmt.Printf("x %-10s %s\n", result.name, result.detail)
		}
	}
}
