package view

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"launcher/core"
)

const (
	HomeTab    = 0
	ShaderTab  = 1
	AccountTab = 2
)

const (
	ShaderDownload  = 0
	ShaderInstalled = 1
)

var MainTabs = []string{"主页", "光影包", "账号"}

type ShaderListState struct {
	Loaded      bool
	Loading     bool
	LoadingMore bool
	Err         string
	MoreErr     string
	Total       int
}

type ShaderDetailState struct {
	Loading bool
	Err     string
}

type State struct {
	Tab int

	mu      sync.RWMutex
	playing bool
	status  string

	version     string
	versionErr  string
	gameMissing bool

	Accounts     []core.Account
	AccountIndex int

	ShaderQuery      string
	ShaderSection    int
	ShaderSectionDir int
	shaderList       []core.Shader
	shaderState      ShaderListState
	installed        []core.ShaderRecord
	shaderProgress   map[string]float64
	shaderImages     map[string][]byte
	imageRequests    map[string]bool
	skins            map[string][]byte
	skinRequests     map[string]bool
	skinRetry        map[string]time.Time
	detail           *core.ShaderDetail
	detailState      ShaderDetailState
	detailID         string

	pageScroll   ui.ScrollState
	viewportRect ui.Rect

	OnPlay            func()
	OnSelectAccount   func(i int)
	OnAddAccount      func()
	OnSignIn          func()
	OnSignInAccount   func(i int)
	OnNeedSkin        func(uuid string)
	OnRefreshSkin     func(uuid string)
	OnRenameAccount   func(i int)
	OnRemoveAccount   func(i int)
	OnSearchShaders   func(query string)
	OnRefreshShaders  func()
	OnLoadMoreShaders func()
	OnInstallShader   func(id string)
	OnRemoveShader    func(filename string)
	OnOpenShader      func(id string)
	OnCloseShader     func()
	OnOpenShaders     func()
	OnOpenData        func()
	Invalidate        func()

	Dialog *Modal
}

func New() *State {
	return &State{
		shaderProgress: map[string]float64{},
		shaderImages:   map[string][]byte{},
		imageRequests:  map[string]bool{},
		skins:          map[string][]byte{},
		skinRequests:   map[string]bool{},
		skinRetry:      map[string]time.Time{},
	}
}

func (s *State) Playing() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.playing
}

func (s *State) SetPlaying(v bool) {
	s.mu.Lock()
	s.playing = v
	s.mu.Unlock()
}

func (s *State) Status() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}

func (s *State) SetStatus(text string) {
	s.mu.Lock()
	s.status = text
	s.mu.Unlock()
}

func (s *State) GameInfo() (string, string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.version, s.versionErr, s.gameMissing
}

func (s *State) SetGameInfo(version, err string, missing bool) {
	s.mu.Lock()
	s.version, s.versionErr, s.gameMissing = version, err, missing
	s.mu.Unlock()
}

func (s *State) Account() (core.Account, bool) {
	if s.AccountIndex < 0 || s.AccountIndex >= len(s.Accounts) {
		return core.Account{}, false
	}
	return s.Accounts[s.AccountIndex], true
}

func (s *State) ShaderList() ([]core.Shader, ShaderListState) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.shaderList, s.shaderState
}

func (s *State) StartShaderSearch() {
	s.mu.Lock()
	s.shaderList = nil
	s.shaderState = ShaderListState{Loading: true}
	s.mu.Unlock()
}

func (s *State) SetShaderList(list []core.Shader, total int) {
	s.mu.Lock()
	if list == nil {
		list = []core.Shader{}
	}
	s.shaderList = list
	s.shaderState = ShaderListState{Loaded: true, Total: total}
	s.mu.Unlock()
}

func (s *State) AppendShaderList(list []core.Shader, total int) {
	s.mu.Lock()
	s.shaderList = append(s.shaderList, list...)
	s.shaderState.LoadingMore = false
	s.shaderState.MoreErr = ""
	s.shaderState.Total = total
	s.mu.Unlock()
}

func (s *State) SetShaderError(err string) {
	s.mu.Lock()
	s.shaderList = nil
	s.shaderState = ShaderListState{Err: err}
	s.mu.Unlock()
}

func (s *State) SetShaderLoadingMore(loading bool) {
	s.mu.Lock()
	s.shaderState.LoadingMore = loading
	s.mu.Unlock()
}

func (s *State) SetShaderMoreError(err string) {
	s.mu.Lock()
	s.shaderState.LoadingMore = false
	s.shaderState.MoreErr = err
	s.mu.Unlock()
}

func (s *State) ShaderByID(id string) (core.Shader, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, shader := range s.shaderList {
		if shader.ID == id {
			return shader, true
		}
	}
	return core.Shader{}, false
}

func (s *State) LoadMoreShaders() {
	s.mu.RLock()
	state := s.shaderState
	count := len(s.shaderList)
	s.mu.RUnlock()
	if !state.Loaded || state.Loading || state.LoadingMore || state.Err != "" || state.MoreErr != "" {
		return
	}
	if count >= state.Total {
		return
	}
	if s.OnLoadMoreShaders != nil {
		s.OnLoadMoreShaders()
	}
}

func (s *State) SetShaderSection(section int) {
	if s.ShaderSection == section {
		return
	}
	if section > s.ShaderSection {
		s.ShaderSectionDir = 1
	} else {
		s.ShaderSectionDir = -1
	}
	s.ShaderSection = section
	s.mu.Lock()
	s.detailID = ""
	s.detail = nil
	s.detailState = ShaderDetailState{}
	s.mu.Unlock()
	if s.Invalidate != nil {
		s.Invalidate()
	}
}

func (s *State) ScrollOffset() float32 {
	return s.pageScroll.Y
}

func (s *State) RestoreScroll(y float32) {
	s.pageScroll.ScrollTo(0, y, ui.Animation{})
}

func (s *State) Installed() []core.ShaderRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.installed
}

func (s *State) SetInstalled(records []core.ShaderRecord) {
	s.mu.Lock()
	s.installed = records
	s.mu.Unlock()
}

func (s *State) InstalledFile(project string) (string, bool) {
	if project == "" {
		return "", false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, record := range s.installed {
		if record.Project == project {
			return record.Filename, true
		}
	}
	return "", false
}

func (s *State) InstalledAuthor(project string) string {
	if project == "" {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, record := range s.installed {
		if record.Project == project {
			return record.Author
		}
	}
	return ""
}

func (s *State) ShaderProgress(id string) (float32, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.shaderProgress[id]
	return float32(value), ok
}

func (s *State) SetShaderProgress(id string, fraction float64) {
	s.mu.Lock()
	if s.shaderProgress == nil {
		s.shaderProgress = map[string]float64{}
	}
	s.shaderProgress[id] = fraction
	s.mu.Unlock()
}

func (s *State) ClearShaderProgress(id string) {
	s.mu.Lock()
	delete(s.shaderProgress, id)
	s.mu.Unlock()
}

func (s *State) ShaderImage(url string) []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.shaderImages[url]
}

func (s *State) SetShaderImage(url string, data []byte) {
	s.mu.Lock()
	if s.shaderImages == nil {
		s.shaderImages = map[string][]byte{}
	}
	s.shaderImages[url] = data
	s.mu.Unlock()
}

func (s *State) RequestShaderImage(url string) bool {
	if url == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.imageRequests == nil {
		s.imageRequests = map[string]bool{}
	}
	if s.imageRequests[url] {
		return false
	}
	s.imageRequests[url] = true
	return true
}

func (s *State) DetailOpen() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.detailID != ""
}

func (s *State) OpenShaderDetail(id string) {
	s.mu.Lock()
	s.detailID = id
	s.detail = nil
	s.detailState = ShaderDetailState{Loading: true}
	s.mu.Unlock()
}

func (s *State) ShaderDetail() (*core.ShaderDetail, ShaderDetailState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.detail, s.detailState, s.detailID != ""
}

func (s *State) SetShaderDetail(detail core.ShaderDetail) {
	s.mu.Lock()
	s.detail = &detail
	s.detailState = ShaderDetailState{}
	s.mu.Unlock()
}

func (s *State) SetShaderDetailError(err string) {
	s.mu.Lock()
	s.detail = nil
	s.detailState = ShaderDetailState{Err: err}
	s.mu.Unlock()
}

func (s *State) CloseShaderDetail() {
	s.mu.Lock()
	s.detailID = ""
	s.detail = nil
	s.detailState = ShaderDetailState{}
	s.mu.Unlock()
}

func (s *State) GoTo(tab int) {
	s.goTo(tab)
}

func (s *State) goTo(tab int) {
	s.Tab = tab
	if tab == ShaderTab {
		_, state := s.ShaderList()
		if !state.Loaded && !state.Loading && s.OnRefreshShaders != nil {
			s.OnRefreshShaders()
		}
	}
	if s.Invalidate != nil {
		s.Invalidate()
	}
}

func (s *State) Skin(uuid string) []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.skins[uuid]
}

func (s *State) HasSkin(uuid string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.skins[uuid]) > 0
}

func (s *State) SetSkin(uuid string, data []byte) {
	s.mu.Lock()
	if s.skins == nil {
		s.skins = map[string][]byte{}
	}
	s.skins[uuid] = data
	s.mu.Unlock()
}

func (s *State) ClearSkin(uuid string) {
	s.mu.Lock()
	delete(s.skins, uuid)
	s.mu.Unlock()
}

func (s *State) BeginSkin(uuid string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.skinRequests == nil {
		s.skinRequests = map[string]bool{}
	}
	if s.skinRequests[uuid] {
		return false
	}
	if s.skinRetry == nil {
		s.skinRetry = map[string]time.Time{}
	}
	if at, ok := s.skinRetry[uuid]; ok && time.Since(at) < 30*time.Second {
		return false
	}
	s.skinRequests[uuid] = true
	return true
}

func (s *State) EndSkin(uuid string, ok bool) {
	s.mu.Lock()
	delete(s.skinRequests, uuid)
	if !ok {
		if s.skinRetry == nil {
			s.skinRetry = map[string]time.Time{}
		}
		s.skinRetry[uuid] = time.Now()
	}
	s.mu.Unlock()
}

func (s *State) ResetSkin(uuid string) {
	s.mu.Lock()
	delete(s.skinRetry, uuid)
	s.mu.Unlock()
}
