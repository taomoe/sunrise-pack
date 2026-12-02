package view

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"launcher/core"
	"launcher/view/components"
)

func View(s *State) func(c *ui.Context) {
	return s.view
}

func (s *State) view(c *ui.Context) {
	c.SetTheme(components.Theme())
	root := c.Root()
	root.Background(ui.Transparent)
	root.Draw(components.Scene)

	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		s.sidebar(c)
		s.content(c)
	})
	if s.Dialog != nil {
		s.Dialog.Dialog(c)
	}
}

func (s *State) sidebar(c *ui.Context) {
	ui.Column(c).Width(296).Padding(16).Gap(10).
		BorderWidth(0, 1, 0, 0).BorderColor(components.Hairline).
		Gradient(components.White(0.045), components.White(0.008), 180).
		Material(glass.Blur{Radius: 6}).
		Children(func() {
			account, hasAccount := s.Account()
			name, sub := "未登录", "添加一个账户"
			if hasAccount {
				name, sub = account.Name, account.Sub()
			}
			row := ui.Row(c).Padding(8, 12).Gap(12).AlignItems(ui.Center)
			components.RowCard(row)
			row.Children(func() {
				var skin []byte
				if hasAccount && !account.Offline() {
					if s.OnNeedSkin != nil {
						s.OnNeedSkin(account.UUID)
					}
					skin = s.Skin(account.UUID)
				}
				components.ProfileAvatar(c, 40, skin)
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, name).FontSize(14).FontWeight(600).SingleLine().TextColor(components.White(0.95))
					ui.Text(c, sub).FontSize(11).SingleLine().TextColor(components.White(0.40))
				})
				components.Chevron(c)
			})
			if row.Clicked() {
				s.goTo(AccountTab)
			}

			ui.Spacer(c)

			s.versionCard(c)
			if _, clicked := components.PlayButton(c, "开始游戏", s.Playing()); clicked && s.OnPlay != nil {
				s.OnPlay()
			}
		})
}

func (s *State) versionCard(c *ui.Context) {
	version, versionErr, missing := s.GameInfo()
	value := version
	switch {
	case missing:
		value = "未找到 .minerust"
	case versionErr != "":
		value = versionErr
	case value == "":
		value = "未记录版本"
	}
	card := ui.Column(c).Padding(10, 12).Gap(2)
	components.Card(card)
	card.Children(func() {
		ui.Text(c, "游戏版本").FontSize(11).TextColor(components.White(0.50))
		ui.Text(c, value).FontSize(13).FontWeight(600).SingleLine().TextColor(components.White(0.95))
	})
}

func (s *State) content(c *ui.Context) {
	ui.Column(c).Grow(1).Children(func() {
		ui.Box(c).Padding(16, 16, 16, 8).Children(func() {
			chosen := s.Tab
			components.TabBar(c, &chosen, "tabs", MainTabs)
			if chosen != s.Tab {
				s.goTo(chosen)
			}
		})
		scroll := ui.Scroll(c).Grow(1).Padding(0, 16).TrackScroll(&s.pageScroll)
		scroll.Draw(func(p *ui.Painter, r ui.Rect) {
			if s.viewportRect != r {
				s.viewportRect = r
				if s.Invalidate != nil {
					s.Invalidate()
				}
			}
		})
		scroll.Children(func() {
			page := ui.Column(c).Key(s.Tab)
			components.PageTransition(page)
			page.Children(func() {
				switch s.Tab {
				case ShaderTab:
					s.shaderPage(c)
				case AccountTab:
					s.accountPage(c)
				}
			})
		})
	})
}

func (s *State) accountPage(c *ui.Context) {
	ui.Column(c).Gap(12).Padding(0, 0, 8, 0).Children(func() {
		if status := s.Status(); status != "" {
			ui.Text(c, status).FontSize(11.5).Wrap().TextColor(components.White(0.55))
		}
		head := ui.Row(c).PaddingY(4).AlignItems(ui.Center).Justify(ui.SpaceBetween)
		head.Children(func() {
			components.Heading(c, "账号")
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if _, clicked := components.GhostButton(c, "+ 添加离线账户"); clicked && s.OnAddAccount != nil {
					s.OnAddAccount()
				}
				if _, clicked := signInButton(c); clicked && s.OnSignIn != nil {
					s.OnSignIn()
				}
				if _, clicked := components.GhostIconButton(c, components.IconFolder, "打开数据目录"); clicked && s.OnOpenData != nil {
					s.OnOpenData()
				}
			})
		})
		ui.Column(c).Gap(8).Children(func() {
			if len(s.Accounts) == 0 {
				components.ListRow(c, "还没有账户", "添加一个离线账户即可开始游戏", nil)
			}
			for i, account := range s.Accounts {
				s.accountRow(c, i, account)
			}
		})
	})
}

func (s *State) accountRow(c *ui.Context, i int, account core.Account) {
	row := ui.Row(c).Padding(12, 14).Gap(12).AlignItems(ui.Center)
	components.SelectableRow(row, i == s.AccountIndex)
	row.Key("account-" + account.Key() + "-" + strconv.Itoa(i))
	components.Rise(row, i)
	row.PopoverMenu(func(m *ui.Menu) {
		if account.Offline() {
			if m.Item("重命名").Chosen() && s.OnRenameAccount != nil {
				s.OnRenameAccount(i)
			}
		} else {
			if m.Item("刷新皮肤").Chosen() && s.OnRefreshSkin != nil {
				s.OnRefreshSkin(account.UUID)
			}
			if m.Item("重新登录").Chosen() && s.OnSignInAccount != nil {
				s.OnSignInAccount(i)
			}
		}
		if m.Item("删除").Danger().Chosen() && s.OnRemoveAccount != nil {
			s.OnRemoveAccount(i)
		}
	})
	row.Children(func() {
		var skin []byte
		if !account.Offline() {
			if s.OnNeedSkin != nil {
				s.OnNeedSkin(account.UUID)
			}
			skin = s.Skin(account.UUID)
		}
		components.ProfileAvatar(c, 38, skin)
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, account.Name).FontSize(13).FontWeight(600).SingleLine().TextColor(components.White(0.95))
			ui.Text(c, account.Sub()).FontSize(11.5).SingleLine().TextColor(components.White(0.42))
		})
		if i == s.AccountIndex {
			components.Badge(c, "当前")
		}
	})
	if row.Clicked() && s.OnSelectAccount != nil {
		s.OnSelectAccount(i)
	}
}

func signInButton(c *ui.Context) (ui.Element, bool) {
	b := ui.ButtonBase(c).Padding(5, 10).Radius(8).Gap(6).Center().
		Background(components.White(0.06)).Border(1, components.Hairline).
		TextColor(components.White(0.70)).Cursor(ui.CursorPointer).Label("通过微软登录")
	if b.Hovered() {
		b.Background(components.White(0.12)).TextColor(components.Text)
	}
	b.Children(func() {
		ui.Icon(c, components.IconMicrosoft).FontSize(13)
		ui.Text(c, "通过微软登录").FontSize(12)
	})
	return b, b.Clicked()
}
