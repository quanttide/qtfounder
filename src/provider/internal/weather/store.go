package weather

import (
	"encoding/json"
	"errors"
	"log"
	"sync"

	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// SnapshotKey 是天气快照在持久层里的对象键：整份快照一个对象，
// 照 qtcloud-course 每表单对象的惯例（对象根下平铺）。
const SnapshotKey = "weather.json"

// SnapshotBackend 是快照对象的读写后端；quanttide-core 的 storage.Storage 满足
// （对象面 GetObject/PutObject，桶里就是 SnapshotKey 一个对象）。
type SnapshotBackend interface {
	GetObject(key string) ([]byte, error)
	PutObject(key string, data []byte) error
}

// Store 保存 latest 天气快照；backend 非 nil 时把整份快照落到 SnapshotKey。
type Store struct {
	mu      sync.RWMutex
	backend SnapshotBackend
	snap    *Snapshot
}

// NewStore 建存储。backend 为 nil 时纯内存；非 nil 时启动读回 SnapshotKey 快照，
// 读不到或格式坏了就当作没有缓存，不因一份坏对象起不来服务。
func NewStore(backend SnapshotBackend) *Store {
	s := &Store{backend: backend}
	if backend == nil {
		return s
	}
	b, err := backend.GetObject(SnapshotKey)
	if err != nil {
		if !errors.Is(err, corestorage.ErrNotFound) {
			log.Printf("weather store: 读取 %s 失败，忽略旧快照: %v", SnapshotKey, err)
		}
		return s
	}
	var snap Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		log.Printf("weather store: 解析 %s 失败，忽略旧快照: %v", SnapshotKey, err)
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

// Set 保存最新快照；写持久层失败只记日志，不影响内存里的结果返回。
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
	if s.backend == nil {
		return
	}
	b, err := json.MarshalIndent(s.snap, "", "  ")
	if err != nil {
		log.Printf("weather store: 编码失败: %v", err)
		return
	}
	if err := s.backend.PutObject(SnapshotKey, b); err != nil {
		log.Printf("weather store: 写 %s 失败: %v", SnapshotKey, err)
	}
}
