package view

func Notice(title, message string) *Modal {
	return &Modal{
		Open:     true,
		Title:    title,
		Message:  message,
		Confirm:  "知道了",
		NoCancel: true,
	}
}

func Prompt(title, message, value, confirm string) *Modal {
	return &Modal{
		Open:    true,
		Title:   title,
		Message: message,
		Field:   value,
		Prompt:  true,
		Confirm: confirm,
	}
}

func Confirm(title, message, confirm string) *Modal {
	return &Modal{
		Open:    true,
		Title:   title,
		Message: message,
		Confirm: confirm,
	}
}

func Retry(modal *Modal, err error) {
	modal.Open = true
	modal.Error = err.Error()
}

func (s *State) NoGame() *Modal {
	return Notice("找不到游戏文件", "启动器旁边没有 .minerust 文件夹，或者里面缺少 build-manifest.json。请把启动器放进 MineRust 整合包目录后再打开。")
}

func (s *State) NeedsReLogin(reason string) *Modal {
	s.GoTo(AccountTab)
	return Notice("需要重新登录", reason+"。在「账号」页的账户右键菜单里选「重新登录」。")
}

func (s *State) NoAccount() *Modal {
	s.GoTo(AccountTab)
	return Prompt("添加离线账户", "名字为 3 到 16 位字母、数字或下划线。", "", "添加")
}
