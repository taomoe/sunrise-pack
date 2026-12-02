package main

import (
	"errors"
	"flag"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"launcher/core"
	"launcher/view"
)

func main() {
	fs := flag.NewFlagSet("MineRustLauncher", flag.ContinueOnError)
	gameDir := fs.String("game", "", "游戏目录，默认为启动器旁边的 .minerust")
	dataDir := fs.String("data", "", "启动器数据目录，默认为用户目录下的 .minerust-launcher")
	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Fatal(err)
	}
	core.SetGameDir(*gameDir)
	core.SetDataDir(*dataDir)

	l := newLauncher()
	bind(l)
	l.startWork()

	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:     "MineRustLauncher",
			Width:     1024,
			Height:    640,
			MinWidth:  900,
			MinHeight: 560,
			StateKey:  "main",
			Content:   ui.View(view.View(l.state)),
		})
		l.mu.Lock()
		l.window = w
		l.mu.Unlock()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func bind(l *launcher) {
	s := l.state
	s.OnPlay = l.play
	s.OnSelectAccount = l.selectAccount
	s.OnAddAccount = l.addAccount
	s.OnSignIn = l.signIn
	s.OnSignInAccount = l.reSignIn
	s.OnNeedSkin = l.ensureSkin
	s.OnRefreshSkin = l.refreshSkin
	s.OnRenameAccount = l.renameAccount
	s.OnRemoveAccount = l.removeAccount
	s.OnSearchShaders = l.searchShaders
	s.OnRefreshShaders = func() { l.searchShaders(s.ShaderQuery) }
	s.OnLoadMoreShaders = l.loadMoreShaders
	s.OnInstallShader = l.installShader
	s.OnRemoveShader = l.removeShader
	s.OnOpenShader = l.openShader
	s.OnCloseShader = l.closeShader
	s.OnOpenShaders = l.openShaders
	s.OnOpenData = l.openData
}
