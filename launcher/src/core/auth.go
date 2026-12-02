package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	msaDefaultClientID = "88650e7e-efee-4857-b9a9-cf580a00ef43"
	deviceCodeURL      = "https://login.microsoftonline.com/consumers/oauth2/v2.0/devicecode"
	msTokenURL         = "https://login.microsoftonline.com/consumers/oauth2/v2.0/token"
	xblURL             = "https://user.auth.xboxlive.com/user/authenticate"
	xstsURL            = "https://xsts.auth.xboxlive.com/xsts/authorize"
	mcLoginURL         = "https://api.minecraftservices.com/authentication/login_with_xbox"
	mcProfileURL       = "https://api.minecraftservices.com/minecraft/profile"
	msaScope           = "XboxLive.signin offline_access"
)

var (
	authClient  = &http.Client{Timeout: 30 * time.Second}
	ErrCanceled = errors.New("已取消")
)

type DeviceCode struct {
	ClientID        string
	DeviceCode      string
	UserCode        string
	VerificationURI string
	Message         string
	ExpiresAt       time.Time
	Interval        time.Duration
}

type MSTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

type AuthResult struct {
	Name         string
	UUID         string
	AccessToken  string
	RefreshToken string
	XUID         string
	ExpiresAt    time.Time
}

func (a AuthResult) Session() Session {
	return Session{
		Name:         a.Name,
		UUID:         a.UUID,
		AccessToken:  a.AccessToken,
		RefreshToken: a.RefreshToken,
		XUID:         a.XUID,
		ExpiresAt:    a.ExpiresAt,
	}
}

func MSAClientID() string {
	return msaDefaultClientID
}

func StartDeviceCode(clientID string) (DeviceCode, error) {
	form := url.Values{"client_id": {clientID}, "scope": {msaScope}}
	resp, err := authClient.PostForm(deviceCodeURL, form)
	if err != nil {
		return DeviceCode{}, errors.New("无法连接微软登录服务: " + err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return DeviceCode{}, errors.New("读取微软设备码失败")
	}
	if resp.StatusCode != 200 {
		return DeviceCode{}, errors.New("微软设备码申请失败: " + resp.Status)
	}
	var res struct {
		DeviceCode      string  `json:"device_code"`
		UserCode        string  `json:"user_code"`
		VerificationURI string  `json:"verification_uri"`
		Message         string  `json:"message"`
		ExpiresIn       float64 `json:"expires_in"`
		Interval        float64 `json:"interval"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return DeviceCode{}, errors.New("微软设备码无法解析")
	}
	if res.DeviceCode == "" || res.UserCode == "" {
		return DeviceCode{}, errors.New("微软返回的设备码不完整")
	}
	interval := time.Duration(res.Interval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return DeviceCode{
		ClientID:        clientID,
		DeviceCode:      res.DeviceCode,
		UserCode:        res.UserCode,
		VerificationURI: res.VerificationURI,
		Message:         res.Message,
		ExpiresAt:       time.Now().Add(time.Duration(res.ExpiresIn) * time.Second),
		Interval:        interval,
	}, nil
}

func WaitDeviceCode(code DeviceCode, stop <-chan struct{}, status func(string)) (MSTokens, error) {
	wait := code.Interval
	if wait < time.Second {
		wait = 5 * time.Second
	}
	for {
		select {
		case <-stop:
			return MSTokens{}, ErrCanceled
		case <-time.After(wait):
		}
		if time.Now().After(code.ExpiresAt) {
			return MSTokens{}, errors.New("设备码已过期，请重试")
		}
		form := url.Values{
			"client_id":   {code.ClientID},
			"scope":       {msaScope},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"device_code": {code.DeviceCode},
		}
		resp, err := authClient.PostForm(msTokenURL, form)
		if err != nil {
			return MSTokens{}, errors.New("无法连接微软登录服务: " + err.Error())
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if err != nil {
			return MSTokens{}, errors.New("读取微软令牌失败")
		}
		var res struct {
			AccessToken  string  `json:"access_token"`
			RefreshToken string  `json:"refresh_token"`
			ExpiresIn    float64 `json:"expires_in"`
			Error        string  `json:"error"`
		}
		if err := json.Unmarshal(body, &res); err != nil {
			return MSTokens{}, errors.New("微软令牌无法解析")
		}
		if resp.StatusCode == 200 && res.AccessToken != "" {
			return MSTokens{
				AccessToken:  res.AccessToken,
				RefreshToken: res.RefreshToken,
				ExpiresAt:    time.Now().Add(time.Duration(res.ExpiresIn) * time.Second),
			}, nil
		}
		switch res.Error {
		case "authorization_pending", "":
			if status != nil {
				status("正在登录中…（等待微软确认）")
			}
			continue
		case "authorization_declined":
			return MSTokens{}, errors.New("登录被拒绝")
		case "expired_token":
			return MSTokens{}, errors.New("设备码已过期，请重试")
		case "slow_down":
			if status != nil {
				status("正在登录中…（请稍候）")
			}
			wait += 2 * time.Second
			continue
		default:
			return MSTokens{}, errors.New("微软登录失败: " + res.Error)
		}
	}
}

func RefreshMSTokens(refreshToken string) (MSTokens, error) {
	form := url.Values{
		"client_id":     {MSAClientID()},
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"redirect_uri":  {"https://login.microsoftonline.com/common/oauth2/nativeclient"},
		"scope":         {msaScope},
	}
	resp, err := authClient.PostForm(msTokenURL, form)
	if err != nil {
		return MSTokens{}, errors.New("无法连接微软登录服务: " + err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return MSTokens{}, errors.New("读取微软令牌失败")
	}
	var res struct {
		AccessToken  string  `json:"access_token"`
		RefreshToken string  `json:"refresh_token"`
		ExpiresIn    float64 `json:"expires_in"`
		Error        string  `json:"error"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return MSTokens{}, errors.New("微软令牌无法解析")
	}
	if resp.StatusCode != 200 || res.AccessToken == "" {
		if res.Error == "invalid_grant" {
			return MSTokens{}, errors.New("登录已过期，请重新登录")
		}
		return MSTokens{}, errors.New("刷新微软令牌失败: " + res.Error)
	}
	if res.RefreshToken == "" {
		res.RefreshToken = refreshToken
	}
	return MSTokens{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(res.ExpiresIn) * time.Second),
	}, nil
}

func RefreshSession(session Session) (Session, error) {
	if session.RefreshToken == "" {
		return Session{}, errors.New("这个正版账户需要重新登录")
	}
	tokens, err := RefreshMSTokens(session.RefreshToken)
	if err != nil {
		return Session{}, err
	}
	result, err := MSCredentials(tokens)
	if err != nil {
		return Session{}, err
	}
	fresh := result.Session()
	fresh.RefreshToken = tokens.RefreshToken
	if session.Name != "" {
		fresh.Name = session.Name
	}
	if fresh.UUID == "" {
		fresh.UUID = session.UUID
	}
	return fresh, nil
}

func MSCredentials(tokens MSTokens) (AuthResult, error) {
	xbl, err := authPostJSON(xblURL, map[string]any{
		"Properties": map[string]any{
			"AuthMethod": "RPS",
			"SiteName":   "user.auth.xboxlive.com",
			"RpsTicket":  "d=" + tokens.AccessToken,
		},
		"RelyingParty": "http://auth.xboxlive.com",
		"TokenType":    "JWT",
	})
	if err != nil {
		return AuthResult{}, errors.New("Xbox Live 认证失败: " + err.Error())
	}
	xblToken, _ := xbl["Token"].(string)
	if xblToken == "" {
		return AuthResult{}, errors.New("Xbox Live 没有返回令牌")
	}
	xsts, err := authPostJSON(xstsURL, map[string]any{
		"Properties": map[string]any{
			"SandboxId":  "RETAIL",
			"UserTokens": []string{xblToken},
		},
		"RelyingParty": "rp://api.minecraftservices.com/",
		"TokenType":    "JWT",
	})
	if err != nil {
		return AuthResult{}, errors.New("XSTS 认证失败: " + err.Error())
	}
	xstsToken, _ := xsts["Token"].(string)
	uhs, xuid := "", ""
	if claims, ok := xsts["DisplayClaims"].(map[string]any); ok {
		if xui, ok := claims["xui"].([]any); ok && len(xui) > 0 {
			if first, ok := xui[0].(map[string]any); ok {
				uhs, _ = first["uhs"].(string)
				if id, ok := first["xid"].(string); ok {
					xuid = id
				}
			}
		}
	}
	if xstsToken == "" || uhs == "" {
		return AuthResult{}, errors.New("XSTS 没有返回令牌")
	}
	mc, err := authPostJSON(mcLoginURL, map[string]any{
		"identityToken": "XBL3.0 x=" + uhs + ";" + xstsToken,
	})
	if err != nil {
		return AuthResult{}, errors.New("Minecraft 登录失败: " + err.Error())
	}
	accessToken, _ := mc["access_token"].(string)
	if accessToken == "" {
		return AuthResult{}, errors.New("Minecraft 没有返回令牌")
	}
	profile, err := authGetJSON(mcProfileURL, accessToken)
	if err != nil {
		return AuthResult{}, errors.New("没有找到 Minecraft 档案，可能这个账号没有购买游戏")
	}
	name, _ := profile["name"].(string)
	uuid, _ := profile["id"].(string)
	if name == "" || uuid == "" {
		return AuthResult{}, errors.New("没有找到 Minecraft 档案，可能这个账号没有购买游戏")
	}
	expires := time.Now().Add(23 * time.Hour)
	if seconds, ok := mc["expires_in"].(float64); ok && seconds > 60 {
		expires = time.Now().Add(time.Duration(seconds)*time.Second - time.Minute)
	}
	return AuthResult{Name: name, UUID: uuid, AccessToken: accessToken, XUID: xuid, ExpiresAt: expires}, nil
}

func authPostJSON(target string, payload any) (map[string]any, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return authDoJSON(req)
}

func authGetJSON(target, token string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return authDoJSON(req)
}

func authDoJSON(req *http.Request) (map[string]any, error) {
	resp, err := authClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	var res map[string]any
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	return res, nil
}
