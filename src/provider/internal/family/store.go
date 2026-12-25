package family

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// 存储层对外的三类失败语义，handler 据此换算 400/404/409。
var (
	ErrNotFound = errors.New("家庭不存在")
	ErrInvalid  = errors.New("请求不合法")
	ErrConflict = errors.New("家庭已存在")
)

// SnapshotKey 是家庭记忆快照在持久层里的对象键：整份快照一个对象，
// 照 qtcloud-course 每表单对象的惯例（对象根下平铺）。
const SnapshotKey = "families.json"

// SnapshotBackend 是快照对象的读写后端；quanttide-core 的 storage.Storage 满足
// （对象面 GetObject/PutObject，桶里就是 SnapshotKey 一个对象）。
type SnapshotBackend interface {
	GetObject(key string) ([]byte, error)
	PutObject(key string, data []byte) error
}

// Store 是家庭记忆存储；backend 非 nil 时每次写入把整份快照落到 SnapshotKey。
// 所有读写都过互斥锁，返回值是深拷贝，调用方拿到的数据不会被并发改到。
type Store struct {
	mu      sync.RWMutex
	backend SnapshotBackend
	db      database
}

type database struct {
	Families map[string]*Family `json:"families"`
	Events   map[string][]Event `json:"events"`
	NextID   int                `json:"nextId"`
}

func newDatabase() database {
	return database{
		Families: map[string]*Family{},
		Events:   map[string][]Event{},
		NextID:   1,
	}
}

// NewStore 建存储。backend 为 nil 时纯内存；非 nil 时启动读回 SnapshotKey 快照，
// 读不到或格式坏了就回落为空存储，不因一份坏对象起不来服务。
func NewStore(backend SnapshotBackend) *Store {
	s := &Store{backend: backend, db: newDatabase()}
	if backend == nil {
		return s
	}
	b, err := backend.GetObject(SnapshotKey)
	if err != nil {
		if !errors.Is(err, corestorage.ErrNotFound) {
			log.Printf("family store: 读取 %s 失败，改用空存储: %v", SnapshotKey, err)
		}
		return s
	}
	var db database
	if err := json.Unmarshal(b, &db); err != nil {
		log.Printf("family store: 解析 %s 失败，改用空存储: %v", SnapshotKey, err)
		return s
	}
	if db.Families == nil {
		db.Families = map[string]*Family{}
	}
	if db.Events == nil {
		db.Events = map[string][]Event{}
	}
	if db.NextID <= 0 {
		db.NextID = 1
	}
	s.db = db
	return s
}

// saveLocked 把整份快照写回 SnapshotKey；写失败只记日志（内存里的结果照常返回）。
// 调用方必须已持写锁。
func (s *Store) saveLocked() {
	if s.backend == nil {
		return
	}
	b, err := json.MarshalIndent(s.db, "", "  ")
	if err != nil {
		log.Printf("family store: 编码失败: %v", err)
		return
	}
	if err := s.backend.PutObject(SnapshotKey, b); err != nil {
		log.Printf("family store: 写 %s 失败: %v", SnapshotKey, err)
	}
}

// ListFamilies 返回全部家庭，按 ID 升序，稳定顺序方便客户端比对。
func (s *Store) ListFamilies() []*Family {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Family, 0, len(s.db.Families))
	for _, f := range s.db.Families {
		out = append(out, cloneFamily(f))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// GetFamily 取单个家庭；不存在返回 (nil, false)。
func (s *Store) GetFamily(id string) (*Family, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.db.Families[id]
	if !ok {
		return nil, false
	}
	return cloneFamily(f), true
}

// CreateFamily 新增家庭。ID 缺省时按 fam_<N> 顺延生成，显式给了就沿用。
func (s *Store) CreateFamily(in *Family) (*Family, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: 请求体为空", ErrInvalid)
	}
	normed := cloneFamily(in)
	normalizeFamily(normed)
	normed.Name = strings.TrimSpace(normed.Name)
	if normed.Name == "" {
		return nil, fmt.Errorf("%w: name 不能为空", ErrInvalid)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id := strings.TrimSpace(normed.ID)
	if id == "" {
		for {
			id = fmt.Sprintf("fam_%d", s.db.NextID)
			s.db.NextID++
			if _, exists := s.db.Families[id]; !exists {
				break
			}
		}
	} else if !validID(id) {
		return nil, fmt.Errorf("%w: id 只能由字母、数字、下划线或连字符组成", ErrInvalid)
	}
	if _, exists := s.db.Families[id]; exists {
		return nil, fmt.Errorf("%w: %s", ErrConflict, id)
	}

	normed.ID = id
	s.db.Families[id] = normed
	if _, ok := s.db.Events[id]; !ok {
		s.db.Events[id] = []Event{}
	}
	s.saveLocked()
	return cloneFamily(normed), nil
}

// UpdateFamily 按补丁更新家庭；指针字段为 nil 的项不动。
func (s *Store) UpdateFamily(id string, p FamilyPatch) (*Family, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, ok := s.db.Families[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if p.Name != nil {
		name := strings.TrimSpace(*p.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name 不能为空", ErrInvalid)
		}
		f.Name = name
	}
	if p.Members != nil {
		f.Members = append([]string{}, (*p.Members)...)
	}
	if p.Locations != nil {
		f.Locations = append([]string{}, (*p.Locations)...)
	}
	if p.Rooms != nil {
		f.Rooms = append([]string{}, (*p.Rooms)...)
	}
	if p.AreaRules != nil {
		f.AreaRules = make(map[string]string, len(*p.AreaRules))
		for k, v := range *p.AreaRules {
			f.AreaRules[k] = v
		}
	}
	if p.RemindDeadline != nil {
		f.RemindDeadline = *p.RemindDeadline
	}
	if p.RemindLocation != nil {
		f.RemindLocation = *p.RemindLocation
	}
	if p.RemindWeather != nil {
		f.RemindWeather = *p.RemindWeather
	}
	normalizeFamily(f)
	s.saveLocked()
	return cloneFamily(f), nil
}

// DeleteFamily 删家庭及其全部事件；不存在报 NotFound。
func (s *Store) DeleteFamily(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.db.Families[id]; !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	delete(s.db.Families, id)
	delete(s.db.Events, id)
	s.saveLocked()
	return nil
}

// ListEvents 返回某家庭的时间线；家庭不存在报 NotFound。
func (s *Store) ListEvents(familyID string) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.db.Families[familyID]; !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, familyID)
	}
	out := make([]Event, 0, len(s.db.Events[familyID]))
	out = append(out, s.db.Events[familyID]...)
	return out, nil
}

// AddEvent 往某家庭时间线追加一条记录。time 缺省时补当前时间。
func (s *Store) AddEvent(familyID string, e Event) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.db.Families[familyID]; !ok {
		return Event{}, fmt.Errorf("%w: %s", ErrNotFound, familyID)
	}
	if strings.TrimSpace(e.Text) == "" {
		return Event{}, fmt.Errorf("%w: text 不能为空", ErrInvalid)
	}
	if e.Time == "" {
		e.Time = time.Now().Format("2006-01-02 15:04")
	}
	s.db.Events[familyID] = append(s.db.Events[familyID], e)
	s.saveLocked()
	return e, nil
}

func validID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}
