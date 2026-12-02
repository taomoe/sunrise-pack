package core

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	MinecraftVersion = "26.3"
	gameDirName      = ".minerust"
	dataDirName      = ".minerust-launcher"
	manifestName     = "build-manifest.json"
	shaderDirName    = "shaderpacks"
	clientName       = "sunrise-official.exe"
	accountsName     = "accounts.json"
)

var (
	exeDirOverride  string
	gameDirOverride string
	dataDirOverride string
)

func SetExeDir(dir string) {
	exeDirOverride = strings.TrimSpace(dir)
}

func SetGameDir(dir string) {
	gameDirOverride = strings.TrimSpace(dir)
}

func SetDataDir(dir string) {
	dataDirOverride = strings.TrimSpace(dir)
}

func ExeDir() string {
	if exeDirOverride != "" {
		return absolute(exeDirOverride)
	}
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

func GameDir() string {
	if gameDirOverride != "" {
		return absolute(gameDirOverride)
	}
	return filepath.Join(ExeDir(), gameDirName)
}

func DataDir() string {
	if dataDirOverride != "" {
		return absolute(dataDirOverride)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return dataDirName
	}
	return filepath.Join(home, dataDirName)
}

func ShaderDir() string {
	return filepath.Join(GameDir(), shaderDirName)
}

func ClientPath() string {
	return filepath.Join(GameDir(), clientName)
}

func absolute(path string) string {
	if full, err := filepath.Abs(path); err == nil {
		return full
	}
	return path
}
