package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Account struct {
	Name string `json:"name"`
	UUID string `json:"uuid,omitempty"`
}

func (a Account) Offline() bool {
	return strings.TrimSpace(a.UUID) == ""
}

func (a Account) Key() string {
	if a.Offline() {
		return "offline:" + strings.ToLower(strings.TrimSpace(a.Name))
	}
	return strings.ToLower(strings.TrimSpace(a.UUID))
}

func (a Account) Sub() string {
	if a.Offline() {
		return "离线账户"
	}
	return "微软账户"
}

type Accounts struct {
	List     []Account `json:"accounts"`
	Selected string    `json:"selected"`
}

func LoadAccounts() *Accounts {
	book := &Accounts{}
	if text, err := os.ReadFile(filepath.Join(DataDir(), accountsName)); err == nil {
		_ = json.Unmarshal(text, book)
	}
	book.normalize()
	return book
}

func (a *Accounts) normalize() {
	kept := make([]Account, 0, len(a.List))
	seen := map[string]bool{}
	for _, account := range a.List {
		account.Name = strings.TrimSpace(account.Name)
		account.UUID = strings.TrimSpace(account.UUID)
		if account.Offline() {
			if !ValidOfflineName(account.Name) {
				continue
			}
		} else if account.Name == "" {
			account.Name = account.UUID
		}
		key := account.Key()
		if seen[key] {
			continue
		}
		seen[key] = true
		kept = append(kept, account)
	}
	a.List = kept
	index := a.Index()
	if index < 0 {
		if len(kept) > 0 {
			a.Selected = kept[0].Key()
		} else {
			a.Selected = ""
		}
		return
	}
	a.Selected = kept[index].Key()
}

func (a *Accounts) Index() int {
	selected := strings.ToLower(strings.TrimSpace(a.Selected))
	if selected == "" {
		return -1
	}
	for i, account := range a.List {
		if strings.ToLower(account.Key()) == selected {
			return i
		}
	}
	for i, account := range a.List {
		if account.Offline() && strings.EqualFold(account.Name, a.Selected) {
			return i
		}
	}
	return -1
}

func (a *Accounts) Current() (Account, bool) {
	index := a.Index()
	if index < 0 || index >= len(a.List) {
		return Account{}, false
	}
	return a.List[index], true
}

func (a *Accounts) Add(name string) error {
	name = strings.TrimSpace(name)
	if !ValidOfflineName(name) {
		return errors.New("账户名需要 3 到 16 位字母、数字或下划线")
	}
	for _, account := range a.List {
		if account.Offline() && strings.EqualFold(account.Name, name) {
			a.Selected = account.Key()
			return a.save()
		}
	}
	account := Account{Name: name}
	a.List = append(a.List, account)
	a.Selected = account.Key()
	return a.save()
}

func (a *Accounts) AddMicrosoft(result AuthResult) error {
	name := strings.TrimSpace(result.Name)
	uuid := strings.TrimSpace(result.UUID)
	if name == "" || uuid == "" {
		return errors.New("微软账户信息不完整")
	}
	for i, account := range a.List {
		if strings.EqualFold(account.UUID, uuid) {
			a.List[i].Name = name
			a.Selected = a.List[i].Key()
			return a.save()
		}
	}
	account := Account{Name: name, UUID: uuid}
	a.List = append(a.List, account)
	a.Selected = account.Key()
	return a.save()
}

func (a *Accounts) Rename(index int, name string) error {
	name = strings.TrimSpace(name)
	if index < 0 || index >= len(a.List) {
		return errors.New("没有这个账户")
	}
	if !a.List[index].Offline() {
		return errors.New("正版账户不能在启动器里重命名")
	}
	if !ValidOfflineName(name) {
		return errors.New("账户名需要 3 到 16 位字母、数字或下划线")
	}
	for i, account := range a.List {
		if i != index && account.Offline() && strings.EqualFold(account.Name, name) {
			return errors.New("已经有同名的账户了")
		}
	}
	old := a.List[index].Key()
	a.List[index].Name = name
	if strings.EqualFold(a.Selected, old) {
		a.Selected = a.List[index].Key()
	}
	return a.save()
}

func (a *Accounts) Remove(index int) error {
	if index < 0 || index >= len(a.List) {
		return errors.New("没有这个账户")
	}
	removed := a.List[index]
	a.List = append(a.List[:index], a.List[index+1:]...)
	if !removed.Offline() {
		_ = DropSession(removed.UUID)
	}
	if strings.EqualFold(a.Selected, removed.Key()) {
		a.Selected = ""
		if len(a.List) > 0 {
			a.Selected = a.List[0].Key()
		}
	}
	return a.save()
}

func (a *Accounts) Select(index int) error {
	if index < 0 || index >= len(a.List) {
		return errors.New("没有这个账户")
	}
	a.Selected = a.List[index].Key()
	return a.save()
}

func (a *Accounts) save() error {
	if err := os.MkdirAll(DataDir(), 0o700); err != nil {
		return err
	}
	text, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(DataDir(), accountsName), append(text, '\n'), 0o600)
}

func ValidOfflineName(name string) bool {
	if len(name) < 3 || len(name) > 16 {
		return false
	}
	for _, r := range name {
		if r < 0x80 && (r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			continue
		}
		return false
	}
	return true
}
