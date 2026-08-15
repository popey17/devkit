package git

import (
	"fmt"
	"os/exec"
	"strings"
)

func checkGitBranch(root string) (string, int, error) {
	gitBranch := ""
	count := 0

	cmd1 := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd1.Dir = root
	_, err := cmd1.Output()

	if err != nil {
		return "", 0, err
	}

	cmd2 := exec.Command("git", "branch", "--show-current")
	cmd2.Dir = root
	out, err := cmd2.Output()
	if err != nil {
		return "", 0, err
	}

	gitBranch = strings.TrimSpace(string(out))

	cmd3 := exec.Command("git", "status", "--porcelain")
	cmd3.Dir = root

	modifiedFiles, err := cmd3.Output()

	if strings.TrimSpace(string(modifiedFiles)) != "" {
		count = len(strings.Split(strings.TrimSpace(string(modifiedFiles)), "\n"))
	} else {
		count = 0
	}

	return gitBranch, count, nil
}

func PrintGit(root string) {
	git, modifiedFiles, _ := checkGitBranch(root)
	fmt.Println("-----------")
	fmt.Println("Git Status")
	fmt.Println("-----------")
	if git == "" {
		fmt.Println("Not a git repository")
	} else {
		fmt.Printf("Git Branch: %s\n", git)
		fmt.Printf("Modified Files: %d\n", modifiedFiles)
	}
}
