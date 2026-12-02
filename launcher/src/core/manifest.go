package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Manifest struct {
	Base     string   `json:"base"`
	Profile  string   `json:"profile"`
	Minerust string   `json:"minerust"`
	Mods     []string `json:"mods"`
}

func GamePresent() bool {
	info, err := os.Stat(GameDir())
	return err == nil && info.IsDir()
}

func LoadManifest() (Manifest, error) {
	path := filepath.Join(GameDir(), manifestName)
	text, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, errors.New("读取 " + manifestName + " 失败")
	}
	var manifest Manifest
	if err := json.Unmarshal(text, &manifest); err != nil {
		return Manifest{}, errors.New(manifestName + " 无法解析")
	}
	return manifest, nil
}

func ResourcesDir() string {
	root := filepath.Join(GameDir(), ".local", "sunrise-client")
	current := filepath.Join(root, MinecraftVersion)
	if info, err := os.Stat(current); err == nil && info.IsDir() {
		return current
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return current
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].IsDir() {
			return filepath.Join(root, entries[i].Name())
		}
	}
	return current
}
