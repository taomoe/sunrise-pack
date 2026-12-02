package main

import (
	"sync"

	"github.com/egoist/mygo"

	"launcher/core"
	"launcher/view"
)

type launcher struct {
	state    *view.State
	accounts *core.Accounts

	mu          sync.Mutex
	window      *mygo.Window
	savedScroll float32
}

func newLauncher() *launcher {
	accounts := core.LoadAccounts()
	l := &launcher{accounts: accounts}
	l.state = view.New()
	l.state.Accounts = accounts.List
	index := accounts.Index()
	if index < 0 {
		index = 0
	}
	l.state.AccountIndex = index
	l.state.SetInstalled(core.LoadInstalled())
	l.state.Invalidate = l.invalidate
	if !core.GamePresent() {
		l.state.Dialog = l.state.NoGame()
	}
	return l
}

func (l *launcher) startWork() {
	go l.loadGameInfo()
	go l.beginShaderSearch("")
}

func (l *launcher) invalidate() {
	l.mu.Lock()
	w := l.window
	l.mu.Unlock()
	if w != nil {
		w.Invalidate()
	}
}

func (l *launcher) alert(title, message string) {
	l.state.Dialog = view.Notice(title, message)
	l.invalidate()
}

func (l *launcher) show(modal *view.Modal) {
	l.state.Dialog = modal
	l.invalidate()
}

func (l *launcher) closeDialog() {
	l.state.Dialog = nil
	l.state.SetStatus("")
	l.invalidate()
}

func (l *launcher) reloadAccounts() {
	l.accounts = core.LoadAccounts()
	l.state.Accounts = l.accounts.List
	index := l.accounts.Index()
	if index < 0 {
		index = 0
	}
	l.state.AccountIndex = index
}
