package view

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"launcher/core"
	"launcher/view/components"
)

func (s *State) shaderPage(c *ui.Context) {
	ui.Column(c).Gap(12).Children(func() {
		s.shaderHeader(c)
		if s.DetailOpen() {
			s.shaderDetailPage(c)
			return
		}
		body := ui.Column(c).Gap(12).Key("shader-body-" + strconv.Itoa(s.ShaderSection))
		components.SectionTransition(body, s.ShaderSectionDir)
		body.Children(func() {
			switch s.ShaderSection {
			case ShaderInstalled:
				s.shaderInstalledList(c)
			default:
				s.shaderDownloadList(c)
			}
		})
	})
}

func (s *State) shaderHeader(c *ui.Context) {
	head := ui.Row(c).PaddingY(4).AlignItems(ui.Center).Justify(ui.SpaceBetween)
	head.Children(func() {
		components.Heading(c, "光影包")
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			chosen := s.ShaderSection
			components.SegTabs(c, &chosen, "shader-section", []components.Tab{
				{Label: "下载"},
				{Label: "已安装", Count: len(s.Installed()), ShowZero: true},
			})
			s.SetShaderSection(chosen)
			if _, clicked := components.GhostIconButton(c, components.IconFolder, "打开光影包文件夹"); clicked && s.OnOpenShaders != nil {
				s.OnOpenShaders()
			}
		})
	})
}

func (s *State) shaderDownloadList(c *ui.Context) {
	s.shaderToolbar(c)
	list, state := s.ShaderList()
	switch {
	case state.Loading:
		s.shaderSkeleton(c)
		return
	case state.Err != "":
		components.ListRow(c, "光影列表加载失败", state.Err, nil)
		return
	case !state.Loaded:
		s.shaderSkeleton(c)
		return
	case len(list) == 0:
		components.EmptyPanel(c, 160, "没有找到匹配的光影包")
		return
	}
	ui.Column(c).Gap(8).Children(func() {
		for i, shader := range list {
			s.shaderRow(c, i, shader)
		}
	})
	s.shaderSentinel(c)
}

func (s *State) shaderToolbar(c *ui.Context) {
	row := ui.Row(c).Gap(8).AlignItems(ui.Center)
	row.Children(func() {
		field := ui.TextInput(c, &s.ShaderQuery).Placeholder("搜索光影包").
			Padding(6, 10).Radius(9).FontSize(12.5).Grow(1)
		field.Background(components.White(0.06)).Border(1, components.White(0.10))
		if field.Submitted() && s.OnSearchShaders != nil {
			s.OnSearchShaders(s.ShaderQuery)
		}
		if _, clicked := components.PrimaryButton(c, "搜索"); clicked && s.OnSearchShaders != nil {
			s.OnSearchShaders(s.ShaderQuery)
		}
		if _, clicked := components.GhostButton(c, "刷新"); clicked && s.OnRefreshShaders != nil {
			s.OnRefreshShaders()
		}
	})
}

func (s *State) shaderSkeleton(c *ui.Context) {
	ui.Column(c).Gap(8).Children(func() {
		for i := 0; i < 6; i++ {
			row := ui.Row(c).Padding(12, 14).Gap(12).AlignItems(ui.Center).Radius(14).
				Background(components.RowFill).Border(1, components.GlassBorder)
			row.Children(func() {
				components.Skeleton(c, 40, 40, 10)
				ui.Column(c).Grow(1).Gap(6).Children(func() {
					components.Skeleton(c, 150, 12, 6)
					components.Skeleton(c, 260, 10, 5)
				})
				components.Skeleton(c, 74, 28, 8)
			})
		}
	})
}

func (s *State) shaderSentinel(c *ui.Context) {
	list, state := s.ShaderList()
	if state.LoadingMore {
		ui.Row(c).Padding(12, 10).Center().Children(func() {
			components.Spinner(c, 16)
			ui.Text(c, "正在加载更多").FontSize(11.5).TextColor(components.White(0.40))
		})
		return
	}
	if state.MoreErr != "" {
		ui.Row(c).Padding(10, 10).Center().Children(func() {
			ui.Text(c, state.MoreErr).FontSize(11.5).TextColor(ui.Hex("#ffb0b0"))
		})
		return
	}
	if len(list) >= state.Total {
		return
	}
	sentinel := ui.Box(c).Shrink(0).Height(1).FillWidth()
	sentinel.Draw(func(p *ui.Painter, r ui.Rect) {
		viewport := s.viewportRect
		if viewport.H <= 0 {
			return
		}
		if r.Y > viewport.Y+viewport.H {
			return
		}
		if r.Y+r.H < viewport.Y {
			return
		}
		s.LoadMoreShaders()
	})
}

func (s *State) shaderRow(c *ui.Context, i int, shader core.Shader) {
	row := ui.Row(c).Padding(12, 14).Gap(12).AlignItems(ui.Center)
	components.SelectableRow(row, false)
	row.Key("shader-" + shader.ID)
	components.Rise(row, i)
	row.Children(func() {
		components.ModIcon(c, s.ShaderImage(shader.Icon), 40)
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, shader.Name).FontSize(13).FontWeight(600).SingleLine().
				TextColor(components.White(0.95))
			if meta := shaderMeta(shader); meta != "" {
				ui.Text(c, meta).FontSize(10.5).SingleLine().TextColor(components.White(0.36))
			}
			ui.Text(c, shader.Description).FontSize(11.5).SingleLine().
				TextColor(components.White(0.42))
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			s.shaderWebButton(c, shader.ID, shader.Slug)
			s.shaderControl(c, shader)
		})
	})
	if row.Clicked() && s.OnOpenShader != nil {
		s.OnOpenShader(shader.ID)
	}
}

func shaderMeta(shader core.Shader) string {
	parts := []string{}
	if shader.Author != "" {
		parts = append(parts, shader.Author)
	}
	if shader.Downloads > 0 {
		parts = append(parts, "下载 "+countLabel(shader.Downloads))
	}
	return strings.Join(parts, " · ")
}

func countLabel(n int) string {
	if n >= 10000 {
		return strconv.FormatFloat(float64(n)/10000, 'f', 1, 64) + "万"
	}
	text := strconv.Itoa(n)
	if len(text) <= 3 {
		return text
	}
	var out []byte
	for i, digit := range []byte(text) {
		if i > 0 && (len(text)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, digit)
	}
	return string(out)
}

func (s *State) shaderControl(c *ui.Context, shader core.Shader) {
	if fraction, busy := s.ShaderProgress(shader.ID); busy {
		box := ui.Box(c).Size(29, 29).Shrink(0).Center().Role(ui.RoleProgress).Label("下载中")
		box.Children(func() {
			components.ProgressRing(c, 29, 2.6, fraction)
		})
		return
	}
	if filename, installed := s.InstalledFile(shader.ID); installed {
		if _, clicked := components.GhostButton(c, "删除"); clicked && s.OnRemoveShader != nil {
			s.OnRemoveShader(filename)
		}
		return
	}
	if _, clicked := components.PrimaryButton(c, "下载"); clicked && s.OnInstallShader != nil {
		s.OnInstallShader(shader.ID)
	}
}

func (s *State) shaderInstalledList(c *ui.Context) {
	records := s.Installed()
	if len(records) == 0 {
		components.EmptyPanel(c, 160, "还没有安装光影包")
		return
	}
	ui.Column(c).Gap(8).Children(func() {
		for i, record := range records {
			s.shaderInstalledRow(c, i, record)
		}
	})
}

func (s *State) shaderInstalledRow(c *ui.Context, i int, record core.ShaderRecord) {
	name := record.Name
	if name == "" {
		name = record.Filename
	}
	row := ui.Row(c).Padding(12, 14).Gap(12).AlignItems(ui.Center)
	components.SelectableRow(row, false)
	row.Key("installed-shader-" + record.Filename)
	components.Rise(row, i)
	row.Children(func() {
		components.ModIcon(c, s.ShaderImage(record.Icon), 40)
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, name).FontSize(13).FontWeight(600).SingleLine().
				TextColor(components.White(0.95))
			ui.Text(c, installedSub(record)).FontSize(11.5).SingleLine().
				TextColor(components.White(0.42))
		})
		s.shaderWebButton(c, record.Project, record.Slug)
		if _, clicked := components.GhostButton(c, "删除"); clicked && s.OnRemoveShader != nil {
			s.OnRemoveShader(record.Filename)
		}
	})
	if row.Clicked() && record.Project != "" && s.OnOpenShader != nil {
		s.OnOpenShader(record.Project)
	}
}

func (s *State) shaderWebButton(c *ui.Context, id, slug string) {
	link := shaderWebURL(id, slug)
	if link == "" {
		return
	}
	if _, clicked := components.GhostButton(c, "网页"); clicked {
		c.OpenURL(link)
	}
}

func shaderWebURL(id, slug string) string {
	if slug = strings.TrimSpace(slug); slug != "" {
		return "https://modrinth.com/shader/" + url.PathEscape(slug)
	}
	if id = strings.TrimSpace(id); id != "" {
		return "https://modrinth.com/shader/" + url.PathEscape(id)
	}
	return ""
}

func installedSub(record core.ShaderRecord) string {
	parts := []string{record.Filename}
	if record.Version != "" {
		parts = append(parts, record.Version)
	}
	if record.Size > 0 {
		parts = append(parts, core.HumanSize(record.Size))
	}
	return strings.Join(parts, " · ")
}

func (s *State) shaderDetailPage(c *ui.Context) {
	detail, state, open := s.ShaderDetail()
	ui.Column(c).Gap(14).Children(func() {
		if _, clicked := components.GhostButton(c, "返回"); clicked && s.OnCloseShader != nil {
			s.OnCloseShader()
		}
		switch {
		case state.Loading:
			s.shaderDetailSkeleton(c)
		case state.Err != "":
			components.EmptyPanel(c, 200, state.Err)
		case !open || detail == nil:
			components.EmptyPanel(c, 200, "没有找到这个光影包")
		default:
			s.shaderDetailBody(c, *detail)
		}
	})
}

func (s *State) shaderDetailSkeleton(c *ui.Context) {
	ui.Column(c).Gap(14).Children(func() {
		row := ui.Row(c).Padding(14).Gap(14).AlignItems(ui.Center).Radius(16).
			Background(components.RowFill).Border(1, components.GlassBorder)
		row.Children(func() {
			components.Skeleton(c, 64, 64, 14)
			ui.Column(c).Grow(1).Gap(8).Children(func() {
				components.Skeleton(c, 220, 16, 8)
				components.Skeleton(c, 320, 11, 5)
				components.Skeleton(c, 420, 11, 5)
			})
		})
		components.Skeleton(c, 300, 170, 12)
	})
}

func (s *State) shaderDetailBody(c *ui.Context, detail core.ShaderDetail) {
	ui.Column(c).Gap(16).Children(func() {
		hero := ui.Row(c).Padding(14).Gap(14).AlignItems(ui.Center)
		components.Card(hero)
		hero.Children(func() {
			components.ModIcon(c, s.ShaderImage(detail.Icon), 64)
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				ui.Text(c, detail.Name).FontSize(18).FontWeight(700).SingleLine().
					TextColor(components.White(0.95))
				if meta := shaderMeta(detail.Shader); meta != "" {
					ui.Text(c, meta).FontSize(11.5).SingleLine().TextColor(components.White(0.40))
				}
				if detail.Description != "" {
					ui.Text(c, detail.Description).FontSize(12.5).Wrap().
						TextColor(components.White(0.55))
				}
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				s.shaderWebButton(c, detail.ID, detail.Slug)
				s.shaderControl(c, detail.Shader)
			})
		})
		if len(detail.Gallery) == 0 {
			return
		}
		width := s.contentWidth()
		ui.Column(c).Gap(10).Children(func() {
			components.Heading(c, "预览")
			for _, image := range detail.Gallery {
				components.FitWidthImage(c, "gallery:"+image, s.ShaderImage(image), width, 12)
			}
		})
	})
}

func (s *State) contentWidth() float32 {
	width := s.viewportRect.W - 32
	if width < 240 {
		width = 240
	}
	return width
}
