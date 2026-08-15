package project

import (
	"github.com/popey17/devkit/internal/git"
	"fmt"
	"os"
	"path/filepath"
)

type ProjectInfo struct {
	HasGoMod       bool
	HasPackageJson bool
	Type           string
	Name           string
	Framework      string
	PackageManager string
	GitStatus
}

type GitStatus struct {
	GitBranch     string
	ModifiedFiles int
}

func isFileExist(root string, path string) bool {
	_, err := os.Stat(filepath.Join(root, path))
	return err == nil
}

func project(root string) ProjectInfo {

	info := ProjectInfo{}

	info.HasGoMod = isFileExist(root, "go.mod")
	info.HasPackageJson = isFileExist(root, "package.json")

	if info.HasGoMod && !info.HasPackageJson {
		info.Type = "go"
	} else if info.HasPackageJson {
		if info.HasGoMod {
			info.Type = "mixed"
		} else {
			info.Type = "node"
		}

		if isFileExist(root, "package-lock.json") {
			info.PackageManager = "npm"
		} else if isFileExist(root, "yarn.lock") {
			info.PackageManager = "yarn"
		} else if isFileExist(root, "pnpm-lock.yaml") {
			info.PackageManager = "pnpm"
		}

		fileContent, err := loadPackageJSON(filepath.Join(root, "package.json"))
		if err != nil {
			fmt.Println(err)
		}

		info.Name = fileContent.Name

		if hasDependency(fileContent, "next") {
			info.Framework = "Next.js"
		} else if hasDependency(fileContent, "expo") {
			info.Framework = "Expo"
		}

	} else {
		info.Type = "unknown"
	}

	return info
}

func PrintProjectInfo(root string) {
	fmt.Println("-----------")
	fmt.Println("Project Info")
	fmt.Println("-----------")
	info := project(root)
	fmt.Printf("Project type: %s\n", info.Type)
	if info.Name != "" {
		fmt.Printf("Name : %s\n", info.Name)
	}

	if info.Framework != "" {
		fmt.Printf("Framework: %s\n", info.Framework)
	}

	if info.PackageManager != "" {
		fmt.Printf("Package Manager: %s\n", info.PackageManager)
	}
	fmt.Println("")

	git.PrintGit(root)
}
