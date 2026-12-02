package main

import (
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"launcher/core"
	"launcher/view"
)

func (l *launcher) selectAccount(i int) {
	if i < 0 || i >= len(l.accounts.List) {
		return
	}
	account := l.accounts.List[i]
	if !account.Offline() {
		if _, ok := core.LoadSession(account.UUID); !ok {
			l.state.AccountIndex = i
			l.invalidate()
			l.reSignIn(i)
			return
		}
	}
	if err := l.accounts.Select(i); err != nil {
		l.alert("切换账户失败", err.Error())
		return
	}
	l.state.AccountIndex = i
	l.state.SetStatus("")
	l.invalidate()
}

func (l *launcher) addAccount() {
	modal := view.Prompt("添加离线账户", "名字为 3 到 16 位字母、数字或下划线。", "", "添加")
	modal.OnOK = func(name string) {
		if err := l.accounts.Add(name); err != nil {
			view.Retry(modal, err)
			l.show(modal)
			return
		}
		l.closeDialog()
		l.reloadAccounts()
		l.invalidate()
	}
	l.show(modal)
}

func (l *launcher) renameAccount(i int) {
	if i < 0 || i >= len(l.accounts.List) {
		return
	}
	account := l.accounts.List[i]
	modal := view.Prompt("重命名离线账户", "名字为 3 到 16 位字母、数字或下划线。", account.Name, "保存")
	modal.OnOK = func(name string) {
		if err := l.accounts.Rename(i, name); err != nil {
			view.Retry(modal, err)
			l.show(modal)
			return
		}
		l.closeDialog()
		l.reloadAccounts()
		l.invalidate()
	}
	l.show(modal)
}

func (l *launcher) removeAccount(i int) {
	if i < 0 || i >= len(l.accounts.List) {
		return
	}
	account := l.accounts.List[i]
	modal := view.Confirm("删除账户", "确定要删除 "+account.Name+" 吗？", "删除")
	modal.OnOK = func(string) {
		if err := l.accounts.Remove(i); err != nil {
			view.Retry(modal, err)
			l.show(modal)
			return
		}
		if !account.Offline() {
			core.DropSkin(account.UUID)
			l.state.ClearSkin(account.UUID)
		}
		l.closeDialog()
		l.reloadAccounts()
		l.invalidate()
	}
	l.show(modal)
}

func (l *launcher) signIn() {
	l.msaSignIn("", nil)
}

func (l *launcher) reSignIn(i int) {
	if i < 0 || i >= len(l.accounts.List) {
		return
	}
	account := l.accounts.List[i]
	if account.Offline() {
		return
	}
	l.msaSignIn(account.UUID, func() {
		l.reloadAccounts()
		l.invalidate()
	})
}

func (l *launcher) msaSignIn(replacing string, before func()) {
	title := "通过微软登录"
	if replacing != "" {
		title = "重新登录正版账户"
	}
	modal := &view.Modal{
		Open:    true,
		Title:   title,
		Message: "正在向微软申请设备码…",
		Confirm: "复制并在浏览器中打开",
	}
	var once sync.Once
	stop := make(chan struct{})
	cancel := func() { once.Do(func() { close(stop) }) }
	modal.OnClose = cancel
	modal.OnOK = func(string) {
		if modal.Error != "" {
			cancel()
			l.closeDialog()
			l.invalidate()
			l.msaSignIn(replacing, before)
		}
	}
	modal.OnCopy = func() {
		if modal.Code == "" {
			return
		}
		mygo.Clipboard.WriteText(modal.Code)
		modal.Hint = "已复制设备码，正在登录中…"
		l.invalidate()
	}
	l.show(modal)
	go watchModal(modal, cancel, l.invalidate)
	go func() {
		if err := l.runDeviceCode(modal, stop); err != nil {
			return
		}
		if before != nil {
			before()
		}
		cancel()
		l.closeDialog()
		l.reloadAccounts()
		l.invalidate()
	}()
}

func (l *launcher) runDeviceCode(modal *view.Modal, stop chan struct{}) error {
	code, err := core.StartDeviceCode(core.MSAClientID())
	if err != nil {
		l.failSignIn(modal, err)
		return err
	}
	if !modal.Open {
		return core.ErrCanceled
	}
	modal.Message = "点下面的按钮会复制设备码并在浏览器中打开登录页，粘贴设备码即可完成登录："
	modal.Code = code.UserCode
	modal.Link = code.VerificationURI
	modal.Hint = "正在登录中…"
	l.invalidate()
	tokens, err := core.WaitDeviceCode(code, stop, func(hint string) {
		if modal.Hint == hint {
			return
		}
		modal.Hint = hint
		l.invalidate()
	})
	if err != nil {
		l.failSignIn(modal, err)
		return err
	}
	result, err := core.MSCredentials(tokens)
	if err != nil {
		l.failSignIn(modal, err)
		return err
	}
	result.RefreshToken = tokens.RefreshToken
	if err := core.SaveSession(result.Session()); err != nil {
		l.failSignIn(modal, err)
		return err
	}
	if err := l.accounts.AddMicrosoft(result); err != nil {
		l.failSignIn(modal, err)
		return err
	}
	return nil
}

func (l *launcher) failSignIn(modal *view.Modal, err error) {
	modal.Error = err.Error()
	modal.Confirm = "重试"
	modal.Message = "登录没有完成，点「重试」会重新向微软申请设备码。"
	modal.Code = ""
	modal.Link = ""
	modal.Hint = ""
	l.invalidate()
}

func watchModal(modal *view.Modal, cancel func(), invalidate func()) {
	for {
		time.Sleep(300 * time.Millisecond)
		if !modal.Open {
			cancel()
			return
		}
	}
}

func (l *launcher) ensureSkin(uuid string) {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" {
		return
	}
	if !l.state.HasSkin(uuid) {
		if raw, _, ok := core.LoadSkin(uuid); ok {
			if face := core.FaceImage(raw); len(face) > 0 {
				l.state.SetSkin(uuid, face)
			}
		}
	}
	if age, ok := core.SkinAge(uuid); ok && age < core.SkinCacheTTL {
		return
	}
	if !l.state.BeginSkin(uuid) {
		return
	}
	go func() {
		raw, err := core.FetchSkin(uuid)
		if err != nil {
			l.state.EndSkin(uuid, false)
			return
		}
		face := core.FaceImage(raw)
		if len(face) == 0 {
			l.state.EndSkin(uuid, false)
			return
		}
		l.state.SetSkin(uuid, face)
		l.state.EndSkin(uuid, true)
		l.invalidate()
	}()
}

func (l *launcher) refreshSkin(uuid string) {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" {
		return
	}
	core.DropSkin(uuid)
	l.state.ResetSkin(uuid)
	l.ensureSkin(uuid)
	l.invalidate()
}
