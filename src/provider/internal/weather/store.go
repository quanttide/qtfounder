package weather

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// Store 保存 latest 天气快照；path 非空时落一份 JSON 快照（临时文件 + rename）。
type Store struct {
	mu   sync.RWMutex
	path string
	snap *Snapshot
}

// NewStore 建存储。path 为空时纯内存；非空时启动读回快照，
// 读不到或格式坏了就当作没有缓存，不因一份坏文件起不来服务。
func NewStore(path string) *Store {
	s := &Store{path: path}
	if path == "" {
		return s
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	var snap Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		log.Printf("weather store: 读取 %s 失败，忽略旧快照: %v", path, err)
		return s
	}
	if snap.Advice.Items == nil {
		snap.Advice.Items = []string{}
	}
	s.snap = &snap
	return s
}

// Get 返回快照副本；没有缓存时返回 (nil, false)。
func (s *Store) Get() (*Snapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.snap == nil {
		return nil, false
	}
	return cloneSnapshot(s.snap), true
}

// Set 保存最新快照；写文件失败只记日志，不影响内存里的结果返回。
func (s *Store) Set(snap *Snapshot) {
	if snap == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snap = cloneSnapshot(snap)
	s.saveLocked()
}

func (s *Store) saveLocked() {
	if s.path == "" {
		return
	}
	b, err := json.MarshalIndent(s.snap, "", "  ")
	if err != nil {
		log.Printf("weather store: 编码失败: %v", err)
		return
	}
	if dir := filepath.Dir(s.path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Printf("weather store: 建目录 %s 失败: %v", dir, err)
			return
		}
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		log.Printf("weather store: 写 %s 失败: %v", tmp, err)
		return
	}
	if err := os.Rename(tmp, s.path); err != nil {
		log.Printf("weather store: 改名到 %s 失败: %v", s.path, err)
	}
}
