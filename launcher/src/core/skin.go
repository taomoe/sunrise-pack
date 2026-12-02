package core

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	SkinCacheTTL   = time.Hour
	skinImageLimit = 2 << 20
)

func skinPath(uuid string) string {
	return filepath.Join(DataDir(), "cache", "skins", uuidKey(uuid)+".png")
}

func LoadSkin(uuid string) ([]byte, time.Time, bool) {
	path := skinPath(uuid)
	info, err := os.Stat(path)
	if err != nil {
		return nil, time.Time{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return nil, time.Time{}, false
	}
	return data, info.ModTime(), true
}

func SkinAge(uuid string) (time.Duration, bool) {
	info, err := os.Stat(skinPath(uuid))
	if err != nil {
		return 0, false
	}
	return time.Since(info.ModTime()), true
}

func DropSkin(uuid string) {
	_ = os.Remove(skinPath(uuid))
}

func SaveSkin(uuid string, data []byte) error {
	path := skinPath(uuid)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".skin-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

func FetchSkin(uuid string) ([]byte, error) {
	texture, err := skinTextureURL(uuid)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodGet, texture, nil)
	if err != nil {
		return nil, errors.New("皮肤地址不可用")
	}
	request.Header.Set("User-Agent", shaderUserAgent)
	resp, err := authClient.Do(request)
	if err != nil {
		return nil, errors.New("无法连接皮肤服务")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("皮肤下载失败: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, skinImageLimit))
	if err != nil || len(data) == 0 {
		return nil, errors.New("皮肤下载失败")
	}
	if len(FaceImage(data)) == 0 {
		return nil, errors.New("皮肤图片无法识别")
	}
	if err := SaveSkin(uuid, data); err != nil {
		return nil, err
	}
	return data, nil
}

func skinTextureURL(uuid string) (string, error) {
	key := uuidKey(uuid)
	if len(key) != 32 || strings.Trim(key, "0123456789abcdef") != "" {
		return "", errors.New("账户 UUID 无效")
	}
	target := "https://sessionserver.mojang.com/session/minecraft/profile/" + key
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return "", errors.New("皮肤地址不可用")
	}
	request.Header.Set("User-Agent", shaderUserAgent)
	resp, err := authClient.Do(request)
	if err != nil {
		return "", errors.New("无法连接皮肤服务")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("皮肤服务返回 %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", errors.New("读取皮肤信息失败")
	}
	var profile struct {
		Properties []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(body, &profile); err != nil {
		return "", errors.New("皮肤信息无法解析")
	}
	for _, property := range profile.Properties {
		if property.Name != "textures" {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(property.Value)
		if err != nil {
			continue
		}
		var textures struct {
			Textures struct {
				Skin struct {
					URL string `json:"url"`
				} `json:"SKIN"`
			} `json:"textures"`
		}
		if json.Unmarshal(decoded, &textures) != nil {
			continue
		}
		if url := strings.TrimSpace(textures.Textures.Skin.URL); url != "" {
			return url, nil
		}
	}
	return "", errors.New("这个账户没有皮肤")
}

func FaceImage(skin []byte) []byte {
	if len(skin) == 0 {
		return nil
	}
	source, err := png.Decode(bytes.NewReader(skin))
	if err != nil {
		return nil
	}
	bounds := source.Bounds()
	if bounds.Dx() < 64 || bounds.Dy() < 32 {
		return nil
	}
	head := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			head.Set(x, y, source.At(bounds.Min.X+8+x, bounds.Min.Y+8+y))
		}
	}
	if bounds.Dy() >= 64 {
		hat := image.NewRGBA(image.Rect(0, 0, 8, 8))
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				hat.Set(x, y, source.At(bounds.Min.X+40+x, bounds.Min.Y+8+y))
			}
		}
		draw.Draw(head, head.Bounds(), hat, image.Point{}, draw.Over)
	}
	face := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			color := head.At(x, y)
			for dy := 0; dy < 8; dy++ {
				for dx := 0; dx < 8; dx++ {
					face.Set(x*8+dx, y*8+dy, color)
				}
			}
		}
	}
	var out bytes.Buffer
	if png.Encode(&out, face) != nil {
		return nil
	}
	return out.Bytes()
}
