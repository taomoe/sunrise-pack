package main

import (
	"errors"
	"time"

	"github.com/egoist/mygo"

	"launcher/core"
	"launcher/view"
)

func (l *launcher) loadGameInfo() {
	if !core.GamePresent() {
		l.state.SetGameInfo("", "", true)
		l.invalidate()
		return
	}
	manifest, err := core.LoadManifest()
	if err != nil {
		l.state.SetGameInfo("", err.Error(), false)
		l.invalidate()
		return
	}
	l.state.SetGameInfo(manifest.Minerust, "", false)
	l.invalidate()
}

func (l *launcher) play() {
	if l.state.Playing() {
		return
	}
	if !core.GamePresent() {
		l.show(l.state.NoGame())
		return
	}
	account, ok := l.state.Account()
	if !ok {
		modal := l.state.NoAccount()
		modal.OnOK = func(name string) {
			if err := l.accounts.Add(name); err != nil {
				view.Retry(modal, err)
				l.show(modal)
				return
			}
			l.closeDialog()
			l.reloadAccounts()
			l.invalidate()
			l.play()
		}
		l.show(modal)
		return
	}
	launch, err := l.launchFor(account)
	if err != nil {
		var stopped launchError
		if errors.As(err, &stopped) {
			l.show(stopped.modal)
		} else {
			l.alert("无法开始游戏", err.Error())
		}
		return
	}
	l.state.SetPlaying(true)
	l.state.SetStatus("")
	l.invalidate()
	pid, err := launch.Start(func(err error) {
		l.state.SetPlaying(false)
		l.state.SetStatus("")
		if err != nil {
			l.alert("游戏已退出", err.Error())
		}
		l.invalidate()
	})
	if err != nil {
		l.state.SetPlaying(false)
		l.state.SetStatus("")
		l.alert("启动失败", err.Error())
		return
	}
	go l.watchGameWindow(pid)
}

func (l *launcher) watchGameWindow(pid int) {
	if pid <= 0 {
		return
	}
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		if !l.state.Playing() {
			return
		}
		if gameWindowVisible(uint32(pid)) {
			time.Sleep(700 * time.Millisecond)
			mygo.App.Quit()
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
}

type launchError struct {
	modal *view.Modal
}

func (e launchError) Error() string { return e.modal.Title }

func (l *launcher) launchFor(account core.Account) (core.Launch, error) {
	if account.Offline() {
		return core.NewLaunch(account, "", 0, 0)
	}
	if account.UUID == "" {
		return core.Launch{}, launchError{l.state.NeedsReLogin("这个正版账户缺少档案")}
	}
	session, err := l.freshSession(account.UUID)
	if err != nil {
		return core.Launch{}, launchError{l.state.NeedsReLogin("正版登录失败: " + err.Error())}
	}
	file, err := core.WriteSessionFile(session)
	if err != nil {
		return core.Launch{}, launchError{view.Notice("无法开始游戏", "写入登录会话失败: "+err.Error())}
	}
	return core.NewLaunch(account, file, 0, 0)
}

func (l *launcher) freshSession(uuid string) (core.Session, error) {
	session, ok := core.LoadSession(uuid)
	if !ok {
		return core.Session{}, errors.New("需要重新登录")
	}
	if session.Fresh() {
		return session, nil
	}
	if session.RefreshToken == "" {
		return core.Session{}, errors.New("需要重新登录")
	}
	fresh, err := core.RefreshSession(session)
	if err != nil {
		return core.Session{}, err
	}
	if fresh.AccessToken == "" {
		return core.Session{}, errors.New("Minecraft 令牌为空，请重新登录")
	}
	if err := core.SaveSession(fresh); err != nil {
		return core.Session{}, errors.New("保存刷新后的令牌失败: " + err.Error())
	}
	return fresh, nil
}
