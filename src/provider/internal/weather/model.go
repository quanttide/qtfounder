// Package weather 每日天气与穿衣建议：取上游天气、按规则算建议、按天缓存。
package weather

// Daily 是当天天气的关键指标（规则引擎的输入）。
type Daily struct {
	TempMin                  float64 `json:"tempMin"`
	TempMax                  float64 `json:"tempMax"`
	PrecipitationProbability float64 `json:"precipitationProbability"`
	WindSpeedMax             float64 `json:"windSpeedMax"`
	UVIndexMax               float64 `json:"uvIndexMax"`
	WeatherCode              int     `json:"weatherCode"`
	Description              string  `json:"description"`
}

// Forecast 是上游一次取回的当日结果。
type Forecast struct {
	Date  string
	Daily Daily
}

// Advice 是规则算出的建议：level 分级，items 具体事项，reason 依据，text 模板文案。
type Advice struct {
	Level  string   `json:"level"`
	Items  []string `json:"items"`
	Reason string   `json:"reason"`
	Text   string   `json:"text"`
}

// Snapshot 是对外返回的当日天气快照；stale 表示上游失败时回退到的旧结果。
type Snapshot struct {
	Date      string `json:"date"`
	Location  string `json:"location"`
	Weather   Daily  `json:"weather"`
	Advice    Advice `json:"advice"`
	Stale     bool   `json:"stale"`
	FetchedAt string `json:"fetchedAt"`
}

func cloneSnapshot(s *Snapshot) *Snapshot {
	if s == nil {
		return nil
	}
	cp := *s
	cp.Advice.Items = append([]string{}, s.Advice.Items...)
	return &cp
}
