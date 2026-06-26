package session

import (
	"sync"
	"time"
)

// State 代表使用者目前的對話狀態
type State string

const (
	StateIdle              State = ""                    // 閒置，等待選單操作
	StateAwaitCharName     State = "await_char_name"    // 等待輸入角色名稱（角色查詢）
	StateAwaitUnionChar    State = "await_union_char"   // 等待輸入角色名稱（聯盟查詢）
	StateAwaitGuildName    State = "await_guild_name"   // 等待輸入公會名稱
	StateAwaitGuildWorld   State = "await_guild_world"  // 等待輸入世界名稱（公會查詢第二步）
)

// Session 儲存單一使用者的暫存資料
type Session struct {
	State           State
	TempData        map[string]string // 跨步驟暫存（例：公會名稱）
	CurrentOCID     string            // 目前查詢中的角色 OCID
	CurrentCharName string            // 目前查詢中的角色名稱（顯示用）
	UpdatedAt       time.Time
}

// Manager 管理所有使用者的 Session（in-memory，重啟後清空）
type Manager struct {
	mu       sync.RWMutex
	sessions map[int64]*Session // key: Telegram user ID
	ttl      time.Duration
}

// NewManager 建立 SessionManager，ttl 為 session 自動清除時間
func NewManager(ttl time.Duration) *Manager {
	m := &Manager{
		sessions: make(map[int64]*Session),
		ttl:      ttl,
	}
	go m.gc()
	return m
}

// Get 取得使用者 session，若不存在則建立新的
func (m *Manager) Get(userID int64) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.sessions[userID]
	if !ok {
		s = &Session{
			State:     StateIdle,
			TempData:  make(map[string]string),
			UpdatedAt: time.Now(),
		}
		m.sessions[userID] = s
	}
	return s
}

// SetState 更新使用者狀態
func (m *Manager) SetState(userID int64, state State) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s := m.sessions[userID]
	if s == nil {
		s = &Session{TempData: make(map[string]string)}
		m.sessions[userID] = s
	}
	s.State = state
	s.UpdatedAt = time.Now()
}

// SetTemp 儲存跨步驟暫存資料
func (m *Manager) SetTemp(userID int64, key, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s := m.sessions[userID]
	if s == nil {
		s = &Session{TempData: make(map[string]string)}
		m.sessions[userID] = s
	}
	s.TempData[key] = value
	s.UpdatedAt = time.Now()
}

// GetTemp 取得跨步驟暫存資料
func (m *Manager) GetTemp(userID int64, key string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if s, ok := m.sessions[userID]; ok {
		return s.TempData[key]
	}
	return ""
}

// SetCharacter 儲存目前查詢角色的 OCID 與名稱（跨步驟保留）
func (m *Manager) SetCharacter(userID int64, ocid, charName string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s := m.sessions[userID]
	if s == nil {
		s = &Session{TempData: make(map[string]string)}
		m.sessions[userID] = s
	}
	s.CurrentOCID = ocid
	s.CurrentCharName = charName
	s.UpdatedAt = time.Now()
}

// Reset 清除使用者狀態回閒置（保留 CurrentOCID 供繼續查詢）
func (m *Manager) Reset(userID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if s, ok := m.sessions[userID]; ok {
		s.State = StateIdle
		s.TempData = make(map[string]string)
		s.UpdatedAt = time.Now()
	}
}

// FullReset 完全清除，包含目前角色資訊
func (m *Manager) FullReset(userID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if s, ok := m.sessions[userID]; ok {
		s.State = StateIdle
		s.TempData = make(map[string]string)
		s.CurrentOCID = ""
		s.CurrentCharName = ""
		s.UpdatedAt = time.Now()
	}
}

// gc 定期清除過期 session
func (m *Manager) gc() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		m.mu.Lock()
		for uid, s := range m.sessions {
			if time.Since(s.UpdatedAt) > m.ttl {
				delete(m.sessions, uid)
			}
		}
		m.mu.Unlock()
	}
}
