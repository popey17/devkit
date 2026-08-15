package project

import (
	"encoding/json"
	"os"
)

type PackageJSON struct {
	Name            string            `json:"name"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

func loadPackageJSON(fileName string) (PackageJSON, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return PackageJSON{}, err
	}

	var jsonData PackageJSON

	err = json.Unmarshal(data, &jsonData)

	if err != nil {
		return PackageJSON{}, err
	}
	return jsonData, nil

}

func hasDependency(pkg PackageJSON, name string) bool {
	_, ok := pkg.Dependencies[name]
	_, devOk := pkg.DevDependencies[name]
	return ok || devOk
}
