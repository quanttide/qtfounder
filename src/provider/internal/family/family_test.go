package family

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

/* ================= 存储层 ================= */

func TestStoreFamilyCRUD(t *testing.T) {
	s := NewStore(nil)

	f, err := s.CreateFamily(&Family{Name: "咱们仨", Members: []string{"我", "爸", "妈"}})
	if err != nil {
		t.Fatalf("CreateFamily: %v", err)
	}
	if f.ID != "fam_1" {
		t.Fatalf("id = %q, want fam_1", f.ID)
	}
	if f.Locations == nil || f.Rooms == nil || f.AreaRules == nil {
		t.Fatalf("缺省集合字段没补成空集合: %+v", f)
	}

	got, ok := s.GetFamily("fam_1")
	if !ok || got.Name != "咱们仨" || len(got.Members) != 3 {
		t.Fatalf("GetFamily = %+v, ok=%v", got, ok)
	}
	// 读出去的副本改动不能落回存储。
	got.Members[0] = "改坏了"
	if again, _ := s.GetFamily("fam_1"); again.Members[0] != "我" {
		t.Fatalf("GetFamily 返回的不是深拷贝: %+v", again)
	}

	list := s.ListFamilies()
	if len(list) != 1 || list[0].ID != "fam_1" {
		t.Fatalf("ListFamilies = %+v", list)
	}

	name := "一家四口"
	rooms := []string{"玄关", "书房"}
	updated, err := s.UpdateFamily("fam_1", FamilyPatch{Name: &name, Rooms: &rooms})
	if err != nil {
		t.Fatalf("UpdateFamily: %v", err)
	}
	if updated.Name != name || len(updated.Rooms) != 2 {
		t.Fatalf("UpdateFamily = %+v", updated)
	}
	// 未提供的字段保持原值。
	if len(updated.Members) != 3 {
		t.Fatalf("Members 被误改: %+v", updated)
	}

	if _, err := s.UpdateFamily("fam_404", FamilyPatch{Name: &name}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("更新不存在的家庭 err = %v, want ErrNotFound", err)
	}
	blank := " "
	if _, err := s.UpdateFamily("fam_1", FamilyPatch{Name: &blank}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("空 name err = %v, want ErrInvalid", err)
	}

	if err := s.DeleteFamily("fam_1"); err != nil {
		t.Fatalf("DeleteFamily: %v", err)
	}
	if _, ok := s.GetFamily("fam_1"); ok {
		t.Fatal("删除后仍能读回")
	}
	if err := s.DeleteFamily("fam_1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("重复删除 err = %v, want ErrNotFound", err)
	}
}

func TestStoreCreateValidation(t *testing.T) {
	s := NewStore(nil)
	if _, err := s.CreateFamily(&Family{Name: ""}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("空 name err = %v, want ErrInvalid", err)
	}
	if _, err := s.CreateFamily(&Family{Name: "x", ID: "bad/id"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("非法 id err = %v, want ErrInvalid", err)
	}
	if _, err := s.CreateFamily(&Family{Name: "x", ID: "fam_1"}); err != nil {
		t.Fatalf("显式 id 创建: %v", err)
	}
	if _, err := s.CreateFamily(&Family{Name: "y", ID: "fam_1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("重复 id err = %v, want ErrConflict", err)
	}
	// 自动生成的 id 要避开已显式占用的号。
	second, err := s.CreateFamily(&Family{Name: "z"})
	if err != nil {
		t.Fatalf("自动 id 创建: %v", err)
	}
	if second.ID != "fam_2" {
		t.Fatalf("自动 id = %q, want fam_2（跳过已占用的 fam_1）", second.ID)
	}
}

func TestStoreEvents(t *testing.T) {
	s := NewStore(nil)
	if _, err := s.CreateFamily(&Family{Name: "咱们仨"}); err != nil {
		t.Fatal(err)
	}

	if _, err := s.AddEvent("fam_404", Event{Text: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("不存在家庭的事件 err = %v, want ErrNotFound", err)
	}
	if _, err := s.AddEvent("fam_1", Event{Text: "  "}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("空 text err = %v, want ErrInvalid", err)
	}

	e, err := s.AddEvent("fam_1", Event{Actor: "妈", Text: "红糖到了。去拿一下哦", Source: "chat_paste"})
	if err != nil {
		t.Fatalf("AddEvent: %v", err)
	}
	if e.Time == "" {
		t.Fatal("time 没补当前时间")
	}
	if _, err := s.AddEvent("fam_1", Event{Time: "昨天 上午", Actor: "妈", Text: "两条都没拿"}); err != nil {
		t.Fatalf("AddEvent: %v", err)
	}

	events, err := s.ListEvents("fam_1")
	if err != nil || len(events) != 2 {
		t.Fatalf("ListEvents = %+v, err=%v", events, err)
	}
	if _, err := s.ListEvents("fam_404"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("不存在家庭的事件列表 err = %v, want ErrNotFound", err)
	}

	// 删家庭要把事件一起删。
	if err := s.DeleteFamily("fam_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListEvents("fam_1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("删后事件 err = %v, want ErrNotFound", err)
	}
}

// fileBackend 用 quanttide-core 的 file 驱动当快照后端（与生产 oss 同一接口），
// 验证快照真的进出持久层、重开能读回。
func fileBackend(t *testing.T, dir string) corestorage.Storage {
	t.Helper()
	st, err := corestorage.New(corestorage.Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("storage file: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// memBackend 是内存版快照后端：验证快照落在哪个对象键上。
type memBackend struct {
	objects map[string][]byte
}

func (m *memBackend) GetObject(key string) ([]byte, error) {
	raw, ok := m.objects[key]
	if !ok {
		return nil, corestorage.ErrNotFound
	}
	return append([]byte(nil), raw...), nil
}

func (m *memBackend) PutObject(key string, data []byte) error {
	m.objects[key] = append([]byte(nil), data...)
	return nil
}

func TestStorePersistence(t *testing.T) {
	dir := t.TempDir()

	s := NewStore(fileBackend(t, dir))
	if _, err := s.CreateFamily(&Family{Name: "咱们仨"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddEvent("fam_1", Event{Text: "记下来了"}); err != nil {
		t.Fatal(err)
	}

	reloaded := NewStore(fileBackend(t, dir))
	f, ok := reloaded.GetFamily("fam_1")
	if !ok || f.Name != "咱们仨" {
		t.Fatalf("重启后家庭 = %+v, ok=%v", f, ok)
	}
	events, err := reloaded.ListEvents("fam_1")
	if err != nil || len(events) != 1 || events[0].Text != "记下来了" {
		t.Fatalf("重启后事件 = %+v, err=%v", events, err)
	}
	// 重启后继续发号，不与已存 id 撞。
	second, err := reloaded.CreateFamily(&Family{Name: "第二家"})
	if err != nil {
		t.Fatalf("重启后创建: %v", err)
	}
	if second.ID != "fam_2" {
		t.Fatalf("重启后新 id = %q, want fam_2", second.ID)
	}
}

func TestSnapshotLivesAtFamiliesJSON(t *testing.T) {
	backend := &memBackend{objects: map[string][]byte{}}
	s := NewStore(backend)
	if _, err := s.CreateFamily(&Family{Name: "咱们仨"}); err != nil {
		t.Fatal(err)
	}
	raw, ok := backend.objects[SnapshotKey]
	if !ok || SnapshotKey != "families.json" {
		t.Fatalf("快照对象键 = %q, 存在=%v", SnapshotKey, ok)
	}
	var db database
	if err := json.Unmarshal(raw, &db); err != nil {
		t.Fatalf("快照不是合法 JSON: %v", err)
	}
	if _, ok := db.Families["fam_1"]; !ok {
		t.Fatal("快照里缺 fam_1")
	}

	reloaded := NewStore(backend)
	if f, ok := reloaded.GetFamily("fam_1"); !ok || f.Name != "咱们仨" {
		t.Fatalf("从快照读回 = %+v, ok=%v", f, ok)
	}
}

func TestNewStoreBrokenSnapshotFallsBackToEmpty(t *testing.T) {
	backend := fileBackend(t, t.TempDir())
	if err := backend.PutObject(SnapshotKey, []byte("{not json")); err != nil {
		t.Fatal(err)
	}
	s := NewStore(backend)
	if _, ok := s.GetFamily("fam_1"); ok {
		t.Fatal("坏快照不该读出家庭")
	}
	if f, err := s.CreateFamily(&Family{Name: "咱们仨"}); err != nil || f.ID != "fam_1" {
		t.Fatalf("坏快照后的创建 = %+v, err=%v", f, err)
	}
}

/* ================= HTTP 层 ================= */

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(NewHandler(NewStore(nil)).Routes())
	t.Cleanup(srv.Close)
	return srv
}

func doJSON(t *testing.T, method, url, body string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func TestHandlerCreateAndRead(t *testing.T) {
	srv := newTestServer(t)

	resp, body := doJSON(t, http.MethodGet, srv.URL+"/family/families", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("空列表 status = %d (%.200s)", resp.StatusCode, body)
	}
	var empty struct {
		Families []json.RawMessage `json:"families"`
		Count    int               `json:"count"`
	}
	if err := json.Unmarshal(body, &empty); err != nil {
		t.Fatalf("空列表不是合法 JSON: %v", err)
	}
	if empty.Count != 0 || len(empty.Families) != 0 {
		t.Fatalf("空列表 = %s", body)
	}
	// 空列表应为 [] 而不是 null，客户端不用判 null。
	if !bytes.Contains(body, []byte(`"families":[]`)) {
		t.Fatalf("空列表编码成 null: %s", body)
	}

	resp, body = doJSON(t, http.MethodPost, srv.URL+"/family/families", `{"name":"咱们仨","members":["我","爸","妈"]}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("创建 status = %d, want 201 (%.200s)", resp.StatusCode, body)
	}
	var created Family
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatalf("创建响应不是合法 JSON: %v", err)
	}
	if created.ID == "" {
		t.Fatalf("创建响应缺 id: %s", body)
	}

	resp, body = doJSON(t, http.MethodGet, srv.URL+"/family/families/"+created.ID, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("读取 status = %d (%.200s)", resp.StatusCode, body)
	}
	var got Family
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("家庭 JSON 解析失败: %v (%.200s)", err, body)
	}
	if got.Name != "咱们仨" || len(got.Members) != 3 {
		t.Fatalf("读取 = %s", body)
	}
}

func TestHandlerUpdateAndDelete(t *testing.T) {
	srv := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, srv.URL+"/family/families", `{"name":"咱们仨"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("创建 status = %d (%.200s)", resp.StatusCode, body)
	}
	var created Family
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatal(err)
	}

	resp, body = doJSON(t, http.MethodPut, srv.URL+"/family/families/"+created.ID, `{"name":"一家四口","remindDeadline":true,"remindWeather":true}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("更新 status = %d, want 200 (%.200s)", resp.StatusCode, body)
	}
	var updated Family
	if err := json.Unmarshal(body, &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Name != "一家四口" || !updated.RemindDeadline || !updated.RemindWeather {
		t.Fatalf("更新结果 = %s", body)
	}

	resp, body = doJSON(t, http.MethodPut, srv.URL+"/family/families/"+created.ID, `{"name":""}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("空 name 更新 status = %d, want 400 (%.200s)", resp.StatusCode, body)
	}

	resp, body = doJSON(t, http.MethodPut, srv.URL+"/family/families/fam_404", `{"name":"x"}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("更新不存在家庭 status = %d, want 404 (%.200s)", resp.StatusCode, body)
	}

	resp, body = doJSON(t, http.MethodDelete, srv.URL+"/family/families/"+created.ID, "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("删除 status = %d, want 204 (%.200s)", resp.StatusCode, body)
	}
	if len(body) != 0 {
		t.Fatalf("204 不应带响应体: %.200s", body)
	}

	resp, body = doJSON(t, http.MethodDelete, srv.URL+"/family/families/"+created.ID, "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("重复删除 status = %d, want 404 (%.200s)", resp.StatusCode, body)
	}
	resp, body = doJSON(t, http.MethodGet, srv.URL+"/family/families/"+created.ID, "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("删后读取 status = %d, want 404 (%.200s)", resp.StatusCode, body)
	}
}

func TestHandlerBadRequests(t *testing.T) {
	srv := newTestServer(t)
	// 先建一个家庭，事件校验用例才有归属（否则先撞 404）。
	if resp, body := doJSON(t, http.MethodPost, srv.URL+"/family/families", `{"name":"咱们仨"}`); resp.StatusCode != http.StatusCreated {
		t.Fatalf("预备家庭 status = %d (%.200s)", resp.StatusCode, body)
	}

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"创建坏 JSON", http.MethodPost, "/family/families", `{`},
		{"创建缺 name", http.MethodPost, "/family/families", `{"members":["我"]}`},
		{"创建空 name", http.MethodPost, "/family/families", `{"name":"   "}`},
		{"创建非法 id", http.MethodPost, "/family/families", `{"id":"bad/id","name":"x"}`},
		{"更新坏 JSON", http.MethodPut, "/family/families/fam_1", `{`},
		{"事件坏 JSON", http.MethodPost, "/family/families/fam_1/events", `{`},
		{"事件空 text", http.MethodPost, "/family/families/fam_1/events", `{"text":""}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp, body := doJSON(t, c.method, srv.URL+c.path, c.body)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (%.200s)", resp.StatusCode, body)
			}
			if !bytes.Contains(body, []byte(`"code":"invalid_request"`)) {
				t.Fatalf("400 响应体口径不对: %.200s", body)
			}
		})
	}
}

func TestHandlerNotFound(t *testing.T) {
	srv := newTestServer(t)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/family/families/fam_404"},
		{http.MethodPut, "/family/families/fam_404"},
		{http.MethodDelete, "/family/families/fam_404"},
		{http.MethodGet, "/family/families/fam_404/events"},
		{http.MethodPost, "/family/families/fam_404/events"},
	} {
		resp, body := doJSON(t, c.method, srv.URL+c.path, `{"text":"x"}`)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s %s status = %d, want 404 (%.200s)", c.method, c.path, resp.StatusCode, body)
		}
		if !bytes.Contains(body, []byte(`"code":"not_found"`)) {
			t.Fatalf("404 响应体口径不对: %.200s", body)
		}
	}
}

func TestHandlerEvents(t *testing.T) {
	srv := newTestServer(t)
	resp, body := doJSON(t, http.MethodPost, srv.URL+"/family/families", `{"name":"咱们仨"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("创建 status = %d (%.200s)", resp.StatusCode, body)
	}
	var created Family
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatal(err)
	}
	base := srv.URL + "/family/families/" + created.ID + "/events"

	resp, body = doJSON(t, http.MethodGet, base, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("空事件列表 status = %d (%.200s)", resp.StatusCode, body)
	}
	var empty struct {
		Events []Event `json:"events"`
		Count  int     `json:"count"`
	}
	if err := json.Unmarshal(body, &empty); err != nil {
		t.Fatalf("空事件列表不是合法 JSON: %v", err)
	}
	if empty.Count != 0 || len(empty.Events) != 0 {
		t.Fatalf("空事件列表 = %s", body)
	}

	resp, body = doJSON(t, http.MethodPost, base, `{"actor":"妈","text":"红糖到了。去拿一下哦","source":"chat_paste"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("加事件 status = %d, want 201 (%.200s)", resp.StatusCode, body)
	}
	var added Event
	if err := json.Unmarshal(body, &added); err != nil {
		t.Fatal(err)
	}
	if added.Time == "" || added.Text == "" {
		t.Fatalf("事件响应缺字段: %s", body)
	}

	resp, body = doJSON(t, http.MethodGet, base, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("事件列表 status = %d (%.200s)", resp.StatusCode, body)
	}
	var list struct {
		Events []Event `json:"events"`
		Count  int     `json:"count"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	if list.Count != 1 || len(list.Events) != 1 {
		t.Fatalf("事件列表 = %s", body)
	}
}

// 并发写：同时建家庭、同时往同一家庭追加事件。跑 -race 时这里能抓住拷贝遗漏。
func TestConcurrentWrites(t *testing.T) {
	srv := newTestServer(t)
	const families = 24
	const events = 40

	var wg sync.WaitGroup
	errs := make(chan error, families+events)

	for i := 0; i < families; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, body := doJSONConcurrent(http.MethodPost, srv.URL+"/family/families",
				fmt.Sprintf(`{"name":"家庭%d"}`, i))
			if resp.StatusCode != http.StatusCreated {
				errs <- fmt.Errorf("创建 status = %d (%.100s)", resp.StatusCode, body)
			}
		}(i)
	}
	wg.Wait()

	resp, body := doJSON(t, http.MethodGet, srv.URL+"/family/families", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("列表 status = %d (%.200s)", resp.StatusCode, body)
	}
	var list struct {
		Families []Family `json:"families"`
		Count    int      `json:"count"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	if list.Count != families || len(list.Families) != families {
		t.Fatalf("并发创建后 count = %d, want %d", list.Count, families)
	}

	target := list.Families[0].ID
	for i := 0; i < events; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, body := doJSONConcurrent(http.MethodPost,
				srv.URL+"/family/families/"+target+"/events", fmt.Sprintf(`{"text":"事件%d"}`, i))
			if resp.StatusCode != http.StatusCreated {
				errs <- fmt.Errorf("事件 status = %d (%.100s)", resp.StatusCode, body)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	resp, body = doJSON(t, http.MethodGet, srv.URL+"/family/families/"+target+"/events", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("事件列表 status = %d (%.200s)", resp.StatusCode, body)
	}
	var eventsList struct {
		Count int `json:"count"`
	}
	if err := json.Unmarshal(body, &eventsList); err != nil {
		t.Fatal(err)
	}
	if eventsList.Count != events {
		t.Fatalf("并发事件数 = %d, want %d", eventsList.Count, events)
	}
}

// doJSONConcurrent 与 doJSON 同口径，但供 goroutine 使用，失败不调用 t.Fatal。
func doJSONConcurrent(method, url, body string) (*http.Response, []byte) {
	req, err := http.NewRequest(method, url, bytes.NewBufferString(body))
	if err != nil {
		return &http.Response{StatusCode: 0}, []byte(err.Error())
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return &http.Response{StatusCode: 0}, []byte(err.Error())
	}
	defer resp.Body.Close() //nolint:errcheck
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}
