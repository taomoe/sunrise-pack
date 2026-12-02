package main

import (
	"os"
	"strings"

	"launcher/core"
	"launcher/view"
)

func (l *launcher) searchShaders(query string) {
	query = strings.TrimSpace(query)
	l.state.ShaderQuery = query
	l.beginShaderSearch(query)
}

func (l *launcher) beginShaderSearch(query string) {
	l.state.CloseShaderDetail()
	l.state.StartShaderSearch()
	l.state.RestoreScroll(0)
	l.invalidate()
	go func() {
		page, err := core.SearchShaders(query, 0, core.ShaderPageSize)
		if err != nil {
			l.state.SetShaderError(err.Error())
			l.invalidate()
			return
		}
		l.state.SetShaderList(page.Shaders, page.Total)
		l.invalidate()
		l.ensureShaders(page.Shaders)
	}()
}

func (l *launcher) loadMoreShaders() {
	list, state := l.state.ShaderList()
	if !state.Loaded || state.Loading || state.LoadingMore || state.Err != "" || state.MoreErr != "" {
		return
	}
	if len(list) >= state.Total {
		return
	}
	offset := len(list)
	query := l.state.ShaderQuery
	l.state.SetShaderLoadingMore(true)
	l.invalidate()
	go func() {
		page, err := core.SearchShaders(query, offset, core.ShaderPageSize)
		if err != nil {
			l.state.SetShaderMoreError(err.Error())
			l.invalidate()
			return
		}
		l.state.AppendShaderList(page.Shaders, page.Total)
		l.invalidate()
		l.ensureShaders(page.Shaders)
	}()
}

func (l *launcher) ensureShaders(shaders []core.Shader) {
	for _, shader := range shaders {
		l.ensureImage(shader.Icon)
	}
}

func (l *launcher) ensureRecords(records []core.ShaderRecord) {
	for _, record := range records {
		l.ensureImage(record.Icon)
	}
}

func (l *launcher) ensureImage(url string) {
	if !l.state.RequestShaderImage(url) {
		return
	}
	go func() {
		data, err := core.FetchImage(url)
		if err != nil {
			data = nil
		}
		l.state.SetShaderImage(url, data)
		l.invalidate()
	}()
}

func (l *launcher) openShader(id string) {
	if id == "" {
		return
	}
	if !l.state.DetailOpen() {
		l.savedScroll = l.state.ScrollOffset()
	}
	l.state.OpenShaderDetail(id)
	l.invalidate()
	author := ""
	if shader, ok := l.state.ShaderByID(id); ok {
		author = shader.Author
	}
	if author == "" {
		author = l.state.InstalledAuthor(id)
	}
	go func() {
		detail, err := core.ShaderProject(id, author)
		if err != nil {
			l.state.SetShaderDetailError(err.Error())
			l.invalidate()
			return
		}
		l.state.SetShaderDetail(detail)
		l.invalidate()
		l.ensureImage(detail.Icon)
		for _, image := range detail.Gallery {
			l.ensureImage(image)
		}
	}()
}

func (l *launcher) closeShader() {
	l.state.CloseShaderDetail()
	l.state.RestoreScroll(l.savedScroll)
	l.invalidate()
}

func (l *launcher) installShader(id string) {
	if id == "" {
		return
	}
	if _, busy := l.state.ShaderProgress(id); busy {
		return
	}
	shader, ok := l.state.ShaderByID(id)
	if !ok {
		return
	}
	l.state.SetShaderProgress(id, 0)
	l.invalidate()
	go func() {
		file, err := core.LatestShaderFile(id)
		if err != nil {
			l.failShader(id, err)
			return
		}
		record := core.ShaderRecord{
			Project:  id,
			Filename: file.Filename,
			Name:     shader.Name,
			Version:  file.Version,
			Author:   shader.Author,
			Slug:     shader.Slug,
			Icon:     shader.Icon,
		}
		err = core.InstallShader(record, file, func(done, total int64) {
			if total <= 0 {
				return
			}
			fraction := float64(done) / float64(total)
			if fraction > 1 {
				fraction = 1
			}
			l.state.SetShaderProgress(id, fraction)
			l.invalidate()
		})
		if err != nil {
			l.failShader(id, err)
			return
		}
		l.state.ClearShaderProgress(id)
		l.state.SetInstalled(core.LoadInstalled())
		l.invalidate()
		l.ensureRecords(l.state.Installed())
	}()
}

func (l *launcher) failShader(id string, err error) {
	l.state.ClearShaderProgress(id)
	l.invalidate()
	l.alert("下载光影包失败", err.Error())
}

func (l *launcher) removeShader(filename string) {
	modal := view.Confirm("删除光影包", "会删除 "+filename+"，无法恢复。", "删除")
	modal.OnOK = func(string) {
		if err := core.RemoveShader(filename); err != nil {
			view.Retry(modal, err)
			l.show(modal)
			return
		}
		l.closeDialog()
		l.state.SetInstalled(core.LoadInstalled())
		l.invalidate()
	}
	l.show(modal)
}

func (l *launcher) openShaders() {
	dir := core.ShaderDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		l.alert("无法打开文件夹", err.Error())
		return
	}
	if err := core.OpenDir(dir); err != nil {
		l.alert("无法打开文件夹", err.Error())
	}
}

func (l *launcher) openData() {
	dir := core.DataDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		l.alert("无法打开文件夹", err.Error())
		return
	}
	if err := core.OpenDir(dir); err != nil {
		l.alert("无法打开文件夹", err.Error())
	}
}
