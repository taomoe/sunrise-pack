package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	shaderUserAgent   = "MineRustLauncher"
	ShaderPageSize    = 20
	shaderProjectType = "shader"
	shaderLoader      = "iris"
)

var modrinthAPIBases = []string{
	"https://mod.mcimirror.top/modrinth/v2",
	"https://api.modrinth.com/v2",
}

var modrinthClient = &http.Client{Timeout: 60 * time.Second}

type Shader struct {
	ID          string
	Slug        string
	Name        string
	Description string
	Author      string
	Icon        string
	Downloads   int
	Categories  []string
}

type ShaderPage struct {
	Shaders []Shader
	Offset  int
	Limit   int
	Total   int
}

type ShaderDetail struct {
	Shader
	Body    string
	Gallery []string
}

type ShaderFile struct {
	Project  string
	Version  string
	Filename string
	URL      string
	Size     int64
}

func SearchShaders(query string, offset, limit int) (ShaderPage, error) {
	if limit <= 0 {
		limit = ShaderPageSize
	}
	if offset < 0 {
		offset = 0
	}
	params := url.Values{}
	params.Set("query", strings.TrimSpace(query))
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	params.Set("index", "downloads")
	facets, err := json.Marshal([][]string{
		{"project_type:" + shaderProjectType},
		{"versions:" + MinecraftVersion},
		{"categories:" + shaderLoader},
	})
	if err != nil {
		return ShaderPage{}, errors.New("无法构造搜索条件")
	}
	params.Set("facets", string(facets))
	var raw rawShaderSearch
	if err := modrinthGet("search?"+params.Encode(), &raw); err != nil {
		return ShaderPage{}, err
	}
	page := ShaderPage{Offset: raw.Offset, Limit: raw.Limit, Total: raw.TotalHits}
	page.Shaders = make([]Shader, 0, len(raw.Hits))
	for _, hit := range raw.Hits {
		shader := Shader{
			ID:          strings.TrimSpace(hit.ProjectID),
			Slug:        strings.TrimSpace(hit.Slug),
			Name:        strings.TrimSpace(hit.Title),
			Description: strings.TrimSpace(hit.Description),
			Author:      strings.TrimSpace(hit.Author),
			Icon:        strings.TrimSpace(hit.IconURL),
			Downloads:   hit.Downloads,
			Categories:  hit.Categories,
		}
		if shader.ID == "" || shader.Name == "" {
			continue
		}
		page.Shaders = append(page.Shaders, shader)
	}
	if page.Limit <= 0 {
		page.Limit = limit
	}
	if page.Total < page.Offset+len(page.Shaders) {
		page.Total = page.Offset + len(page.Shaders)
	}
	return page, nil
}

func ShaderProject(id, author string) (ShaderDetail, error) {
	var raw rawShaderProject
	if err := modrinthGet("project/"+url.PathEscape(id), &raw); err != nil {
		return ShaderDetail{}, err
	}
	detail := ShaderDetail{
		Shader: Shader{
			ID:          firstNonEmpty(strings.TrimSpace(raw.ID), id),
			Slug:        strings.TrimSpace(raw.Slug),
			Name:        strings.TrimSpace(raw.Title),
			Description: strings.TrimSpace(raw.Description),
			Author:      strings.TrimSpace(author),
			Icon:        strings.TrimSpace(raw.IconURL),
			Downloads:   raw.Downloads,
			Categories:  raw.Categories,
		},
		Body: strings.TrimSpace(raw.Body),
	}
	for _, image := range raw.Gallery {
		link := strings.TrimSpace(image.URL)
		if strings.HasPrefix(link, "https://") {
			detail.Gallery = append(detail.Gallery, link)
		}
	}
	return detail, nil
}

func LatestShaderFile(id string) (ShaderFile, error) {
	params := url.Values{}
	loaders, _ := json.Marshal([]string{shaderLoader})
	versions, _ := json.Marshal([]string{MinecraftVersion})
	params.Set("loaders", string(loaders))
	params.Set("game_versions", string(versions))
	var raw []rawShaderVersion
	if err := modrinthGet("project/"+url.PathEscape(id)+"/version?"+params.Encode(), &raw); err != nil {
		return ShaderFile{}, err
	}
	sort.SliceStable(raw, func(i, j int) bool {
		return raw[i].DatePublished.After(raw[j].DatePublished)
	})
	for i := range raw {
		if file, ok := shaderFileOf(raw[i]); ok {
			return file, nil
		}
	}
	return ShaderFile{}, errors.New("没有支持 " + MinecraftVersion + " 的 Iris 光影文件")
}

func shaderFileOf(version rawShaderVersion) (ShaderFile, bool) {
	var chosen *rawShaderFile
	for i := range version.Files {
		file := &version.Files[i]
		if file.Primary {
			chosen = file
			break
		}
		if chosen == nil {
			chosen = file
		}
	}
	if chosen == nil {
		return ShaderFile{}, false
	}
	name := strings.TrimSpace(chosen.Filename)
	if !safeShaderName(name) {
		return ShaderFile{}, false
	}
	link := strings.TrimSpace(chosen.URL)
	if !strings.HasPrefix(link, "https://") {
		return ShaderFile{}, false
	}
	return ShaderFile{
		Project:  firstNonEmpty(strings.TrimSpace(version.ProjectID), ""),
		Version:  strings.TrimSpace(version.VersionNumber),
		Filename: name,
		URL:      link,
		Size:     chosen.Size,
	}, true
}

func modrinthGet(path string, out any) error {
	var lastErr error
	for _, base := range modrinthAPIBases {
		request, err := http.NewRequest(http.MethodGet, base+"/"+path, nil)
		if err != nil {
			return errors.New("Modrinth 请求构造失败")
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("User-Agent", shaderUserAgent)
		resp, err := modrinthClient.Do(request)
		if err != nil {
			lastErr = modrinthError(err)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			if resp.StatusCode == http.StatusNotFound {
				lastErr = errors.New("Modrinth 上找不到这个光影包")
			} else {
				lastErr = fmt.Errorf("Modrinth 返回错误状态 %d", resp.StatusCode)
			}
			continue
		}
		decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
		resp.Body.Close()
		if decodeErr != nil {
			lastErr = errors.New("Modrinth 返回了无法解析的数据")
			continue
		}
		return nil
	}
	return lastErr
}

func modrinthError(err error) error {
	if err == nil {
		return nil
	}
	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) && netErr.Timeout() {
		return errors.New("连接 Modrinth 超时")
	}
	return errors.New("无法连接 Modrinth: " + err.Error())
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

type rawShaderSearch struct {
	Hits []struct {
		ProjectID   string   `json:"project_id"`
		Slug        string   `json:"slug"`
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Author      string   `json:"author"`
		IconURL     string   `json:"icon_url"`
		Downloads   int      `json:"downloads"`
		Categories  []string `json:"categories"`
	} `json:"hits"`
	Offset    int `json:"offset"`
	Limit     int `json:"limit"`
	TotalHits int `json:"total_hits"`
}

type rawShaderProject struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Body        string `json:"body"`
	IconURL     string `json:"icon_url"`
	Gallery     []struct {
		URL string `json:"url"`
	} `json:"gallery"`
	Downloads  int      `json:"downloads"`
	Categories []string `json:"categories"`
}

type rawShaderVersion struct {
	ProjectID     string          `json:"project_id"`
	VersionNumber string          `json:"version_number"`
	DatePublished time.Time       `json:"date_published"`
	Files         []rawShaderFile `json:"files"`
}

type rawShaderFile struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Primary  bool   `json:"primary"`
	Size     int64  `json:"size"`
}
