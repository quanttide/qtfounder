// Package family 家庭记忆服务：家庭档案与家庭事件。
//
// 模型照 data/context/family/platform/provider.go 原型拆出：只保留家庭与事件，
// 快递、收纳、提醒等原型演示数据不进本服务。
package family

// Family 是一个家庭的档案：成员、可放区域、收纳房间与提醒开关。
type Family struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Members        []string          `json:"members"`
	Locations      []string          `json:"locations"` // 快递取回后可放的区域
	Rooms          []string          `json:"rooms"`     // 收纳区域
	AreaRules      map[string]string `json:"areaRules"` // 驿站关键词 → 区域
	RemindDeadline bool              `json:"remindDeadline"`
	RemindLocation bool              `json:"remindLocation"`
	RemindWeather  bool              `json:"remindWeather"`
}

// Event 是家庭时间线上的一条记录。字段名对齐原型：时间用 t，其余沿用。
type Event struct {
	Time   string `json:"t"`
	Actor  string `json:"actor,omitempty"`
	Text   string `json:"text"`
	Source string `json:"source,omitempty"`
}

// FamilyPatch 是 PUT 的部分更新请求体：指针字段缺省表示该项不动。
type FamilyPatch struct {
	Name           *string            `json:"name"`
	Members        *[]string          `json:"members"`
	Locations      *[]string          `json:"locations"`
	Rooms          *[]string          `json:"rooms"`
	AreaRules      *map[string]string `json:"areaRules"`
	RemindDeadline *bool              `json:"remindDeadline"`
	RemindLocation *bool              `json:"remindLocation"`
	RemindWeather  *bool              `json:"remindWeather"`
}

// cloneFamily 深拷贝家庭档案：切片与 map 都复制，读出去的副本不会改到存储。
func cloneFamily(f *Family) *Family {
	if f == nil {
		return nil
	}
	cp := *f
	cp.Members = append([]string{}, f.Members...)
	cp.Locations = append([]string{}, f.Locations...)
	cp.Rooms = append([]string{}, f.Rooms...)
	if f.AreaRules != nil {
		cp.AreaRules = make(map[string]string, len(f.AreaRules))
		for k, v := range f.AreaRules {
			cp.AreaRules[k] = v
		}
	}
	return &cp
}

// normalizeFamily 把缺省字段补成空集合：列表字段编码成 [] 而不是 null，
// 客户端不用对每个字段做 null 判断。
func normalizeFamily(f *Family) {
	if f.Members == nil {
		f.Members = []string{}
	}
	if f.Locations == nil {
		f.Locations = []string{}
	}
	if f.Rooms == nil {
		f.Rooms = []string{}
	}
	if f.AreaRules == nil {
		f.AreaRules = map[string]string{}
	}
}
