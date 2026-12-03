package core

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

type Launch struct {
	Program string
	Dir     string
	Args    []string
}

func NewLaunch(account Account, sessionFile string, width, height int) (Launch, error) {
	dir := GameDir()
	if !GamePresent() {
		return Launch{}, errors.New("找不到游戏目录 " + dir)
	}
	program := ClientPath()
	if _, err := os.Stat(program); err != nil {
		return Launch{}, fmt.Errorf("找不到游戏程序: %s", program)
	}
	// `--home` puts the game's own folder (logs, caches, and the `jars/` folder a mod's
	// `[[jar]]` layers are read from) in the game folder, so the pack ships them and the
	// player's download is self-contained instead of shared under %APPDATA%.
	args := []string{"--game-dir", dir, "--resources", ResourcesDir(), "--home", dir}
	if width > 0 && height > 0 {
		args = append(args, "--width", fmt.Sprint(width), "--height", fmt.Sprint(height))
	}
	if sessionFile != "" {
		args = append(args, "--session-file", sessionFile)
	} else if account.Name != "" {
		args = append(args, "--name", account.Name)
	}
	return Launch{Program: program, Dir: dir, Args: args}, nil
}

func (l Launch) Start(done func(error)) (int, error) {
	cmd := exec.Command(l.Program, l.Args...)
	cmd.Dir = l.Dir
	cmd.Stdout = nil
	cmd.Stderr = nil
	hideConsole(cmd)
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	if done != nil {
		go func() { done(cmd.Wait()) }()
	}
	return cmd.Process.Pid, nil
}
