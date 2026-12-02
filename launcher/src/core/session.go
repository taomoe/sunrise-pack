package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Session struct {
	Name         string
	UUID         string
	AccessToken  string
	RefreshToken string
	XUID         string
	ExpiresAt    time.Time
}

func (s Session) Fresh() bool {
	return s.AccessToken != "" && time.Now().Add(time.Minute).Before(s.ExpiresAt)
}

func SaveSession(session Session) error {
	dir := filepath.Join(DataDir(), "auth")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	body := map[string]any{
		"name":          session.Name,
		"uuid":          session.UUID,
		"access_token":  session.AccessToken,
		"refresh_token": session.RefreshToken,
		"xuid":          session.XUID,
		"user_type":     "msa",
		"expires_at":    session.ExpiresAt.Unix(),
	}
	text, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return os.WriteFile(credentialsPath(session.UUID), text, 0o600)
}

func LoadSession(uuid string) (Session, bool) {
	text, err := os.ReadFile(credentialsPath(uuid))
	if err != nil {
		return Session{}, false
	}
	var body struct {
		Name         string `json:"name"`
		UUID         string `json:"uuid"`
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		XUID         string `json:"xuid"`
		ExpiresAt    int64  `json:"expires_at"`
	}
	if json.Unmarshal(text, &body) != nil {
		return Session{}, false
	}
	session := Session{
		Name:         body.Name,
		UUID:         body.UUID,
		AccessToken:  body.AccessToken,
		RefreshToken: body.RefreshToken,
		XUID:         body.XUID,
	}
	if body.ExpiresAt > 0 {
		session.ExpiresAt = time.Unix(body.ExpiresAt, 0)
	}
	return session, true
}

func DropSession(uuid string) error {
	err := os.Remove(credentialsPath(uuid))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func WriteSessionFile(session Session) (string, error) {
	dir := filepath.Join(DataDir(), "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) > 120*time.Second {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
	body := map[string]any{
		"name":         session.Name,
		"uuid":         uuidKey(session.UUID),
		"access_token": session.AccessToken,
		"user_type":    "msa",
	}
	if session.XUID != "" {
		body["xuid"] = session.XUID
	}
	text, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "session-"+hex.EncodeToString(random[:])+".json")
	if err := os.WriteFile(path, text, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func credentialsPath(uuid string) string {
	return filepath.Join(DataDir(), "auth", "credentials-"+uuidKey(uuid)+".json")
}

func uuidKey(uuid string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(uuid), "-", ""))
}
