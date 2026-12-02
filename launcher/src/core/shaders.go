package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	shaderIndexName  = "shaders.json"
	imageCacheSize   = 16 << 20
	shaderFileLimit  = 256 << 20
	shaderTempPrefix = ".download-"
)

type ShaderRecord struct {
	Project  string `json:"project,omitempty"`
	Filename string `json:"filename"`
	Name     string `json:"name"`
	Version  string `json:"version,omitempty"`
	Author   string `json:"author,omitempty"`
	Slug     string `json:"slug,omitempty"`
	Icon     string `json:"icon,omitempty"`
	Size     int64  `json:"-"`
}

var shaderIndexMu sync.Mutex

type shaderIndexFile struct {
	Packs []ShaderRecord `json:"packs"`
}

func LoadInstalled() []ShaderRecord {
	shaderIndexMu.Lock()
	defer shaderIndexMu.Unlock()
	records := readShaderIndex()
	onDisk := map[string]bool{}
	entries, err := os.ReadDir(ShaderDir())
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			onDisk[name] = true
		}
	}
	changed := false
	kept := make([]ShaderRecord, 0, len(records)+len(onDisk))
	seen := map[string]bool{}
	for _, record := range records {
		if !onDisk[record.Filename] || seen[record.Filename] {
			changed = true
			continue
		}
		seen[record.Filename] = true
		kept = append(kept, record)
	}
	for name := range onDisk {
		if seen[name] {
			continue
		}
		changed = true
		kept = append(kept, ShaderRecord{Filename: name, Name: name})
	}
	for i := range kept {
		if info, err := os.Stat(filepath.Join(ShaderDir(), kept[i].Filename)); err == nil {
			kept[i].Size = info.Size()
		}
	}
	sort.Slice(kept, func(i, j int) bool {
		return strings.ToLower(kept[i].Name) < strings.ToLower(kept[j].Name)
	})
	if changed {
		_ = writeShaderIndex(kept)
	}
	return kept
}

func InstallShader(record ShaderRecord, file ShaderFile, progress func(done, total int64)) error {
	if !safeShaderName(file.Filename) {
		return errors.New("光影文件名不可用")
	}
	if err := os.MkdirAll(ShaderDir(), 0o755); err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodGet, file.URL, nil)
	if err != nil {
		return errors.New("下载地址不可用")
	}
	request.Header.Set("User-Agent", shaderUserAgent)
	resp, err := modrinthClient.Do(request)
	if err != nil {
		return modrinthError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载失败: %s", resp.Status)
	}
	total := resp.ContentLength
	if total <= 0 {
		total = file.Size
	}
	temp, err := os.CreateTemp(ShaderDir(), shaderTempPrefix+"*")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	buffer := make([]byte, 64<<10)
	var done int64
	lastPercent := -1
	for {
		n, readErr := resp.Body.Read(buffer)
		if n > 0 {
			done += int64(n)
			if done > shaderFileLimit {
				_ = temp.Close()
				return errors.New("光影包文件过大")
			}
			if _, err := temp.Write(buffer[:n]); err != nil {
				_ = temp.Close()
				return errors.New("保存光影包失败")
			}
			if progress != nil && total > 0 {
				percent := int(done * 100 / total)
				if percent != lastPercent {
					lastPercent = percent
					progress(done, total)
				}
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			_ = temp.Close()
			return errors.New("下载中断")
		}
	}
	if err := temp.Close(); err != nil {
		return errors.New("保存光影包失败")
	}
	if done <= 0 {
		return errors.New("下载到的文件是空的")
	}
	if progress != nil {
		progress(done, done)
	}
	if err := os.Rename(tempName, filepath.Join(ShaderDir(), file.Filename)); err != nil {
		return errors.New("保存光影包失败")
	}
	record.Filename = file.Filename
	if record.Name == "" {
		record.Name = file.Filename
	}
	return insertShaderRecord(record)
}

func insertShaderRecord(record ShaderRecord) error {
	shaderIndexMu.Lock()
	defer shaderIndexMu.Unlock()
	records := readShaderIndex()
	kept := make([]ShaderRecord, 0, len(records)+1)
	for _, existing := range records {
		if existing.Filename == record.Filename {
			continue
		}
		if record.Project != "" && existing.Project == record.Project {
			_ = os.Remove(filepath.Join(ShaderDir(), existing.Filename))
			continue
		}
		kept = append(kept, existing)
	}
	kept = append(kept, record)
	return writeShaderIndex(kept)
}

func RemoveShader(filename string) error {
	clean := strings.TrimSpace(filename)
	if !safeShaderName(clean) {
		return errors.New("光影文件名不可用")
	}
	if err := os.Remove(filepath.Join(ShaderDir(), clean)); err != nil && !os.IsNotExist(err) {
		return err
	}
	shaderIndexMu.Lock()
	defer shaderIndexMu.Unlock()
	records := readShaderIndex()
	kept := make([]ShaderRecord, 0, len(records))
	for _, record := range records {
		if record.Filename == clean {
			continue
		}
		kept = append(kept, record)
	}
	return writeShaderIndex(kept)
}

func FetchImage(rawURL string) ([]byte, error) {
	rawURL = strings.TrimSpace(rawURL)
	if !strings.HasPrefix(rawURL, "https://") {
		return nil, errors.New("图片地址不可用")
	}
	path := imageCachePath(rawURL)
	if data, err := os.ReadFile(path); err == nil && len(data) > 0 {
		return data, nil
	}
	var lastErr error
	var data []byte
	for _, candidate := range imageCandidates(rawURL) {
		data, lastErr = downloadImage(candidate)
		if lastErr == nil {
			break
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return data, nil
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".image-*")
	if err != nil {
		return data, nil
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(tempName)
		return data, nil
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)
		return data, nil
	}
	if err := os.Rename(tempName, path); err != nil {
		_ = os.Remove(tempName)
	}
	return data, nil
}

func imageCandidates(rawURL string) []string {
	rawURL = strings.TrimSpace(rawURL)
	if !strings.HasPrefix(rawURL, "https://") {
		return nil
	}
	const cdn = "https://cdn.modrinth.com/"
	out := make([]string, 0, 2)
	if strings.HasPrefix(rawURL, cdn) {
		out = append(out, "https://mod.mcimirror.top/"+strings.TrimPrefix(rawURL, cdn))
	}
	out = append(out, rawURL)
	return out
}

func downloadImage(target string) ([]byte, error) {
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, errors.New("图片地址不可用")
	}
	request.Header.Set("User-Agent", shaderUserAgent)
	resp, err := modrinthClient.Do(request)
	if err != nil {
		return nil, modrinthError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("图片下载失败: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, imageCacheSize))
	if err != nil || len(data) == 0 {
		return nil, errors.New("图片下载失败")
	}
	return data, nil
}

func imageCachePath(rawURL string) string {
	sum := sha256.Sum256([]byte(rawURL))
	return filepath.Join(DataDir(), "cache", "images", hex.EncodeToString(sum[:16]))
}

func readShaderIndex() []ShaderRecord {
	var file shaderIndexFile
	text, err := os.ReadFile(filepath.Join(DataDir(), shaderIndexName))
	if err != nil {
		return nil
	}
	if json.Unmarshal(text, &file) != nil {
		return nil
	}
	return file.Packs
}

func writeShaderIndex(records []ShaderRecord) error {
	if err := os.MkdirAll(DataDir(), 0o700); err != nil {
		return err
	}
	text, err := json.MarshalIndent(shaderIndexFile{Packs: records}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(DataDir(), shaderIndexName), append(text, '\n'), 0o600)
}

func safeShaderName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, `\/:*?"<>|`) {
		return false
	}
	return filepath.Base(name) == name
}

func HumanSize(bytes int64) string {
	switch {
	case bytes >= 1<<30:
		return fmt.Sprintf("%.1fGB", float64(bytes)/(1<<30))
	case bytes >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(bytes)/(1<<20))
	case bytes > 0:
		return fmt.Sprintf("%.1fKB", float64(bytes)/(1<<10))
	}
	return "0KB"
}
