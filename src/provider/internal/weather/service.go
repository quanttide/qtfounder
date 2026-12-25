package weather

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrUpstream 表示上游不可用且没有可回退的旧快照。
var ErrUpstream = errors.New("weather: 上游天气服务不可用")

var shanghai = time.FixedZone("Asia/Shanghai", 8*60*60)

// Service 负责每日取数、规则计算与按天缓存：同一天同地点命中快照不再打上游；
// 上游失败时若有同一地点的旧快照回旧值并标 stale，没有则报错。
// 地点变了（QTFOUNDER_WEATHER_LOCATION/LAT/LON）不拿旧城市的快照冒充，直接重取。
type Service struct {
	client   *Client
	store    *Store
	location string
	lat      string
	lon      string
	now      func() time.Time
}

func NewService(client *Client, store *Store, location, lat, lon string) *Service {
	return &Service{
		client:   client,
		store:    store,
		location: location,
		lat:      lat,
		lon:      lon,
		now:      time.Now,
	}
}

// Today 返回当天的天气与穿衣建议快照。
func (s *Service) Today(ctx context.Context) (*Snapshot, error) {
	now := s.now().In(shanghai)
	today := now.Format("2006-01-02")
	if cached, ok := s.store.Get(); ok && cached.Date == today && cached.Location == s.location {
		return cached, nil
	}

	forecast, err := s.client.Forecast(ctx, s.lat, s.lon)
	if err != nil {
		if cached, ok := s.store.Get(); ok && cached.Location == s.location {
			cached.Stale = true
			return cached, nil
		}
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	snap := &Snapshot{
		Date:      forecast.Date,
		Location:  s.location,
		Weather:   forecast.Daily,
		Advice:    Advise(forecast.Daily),
		Stale:     false,
		FetchedAt: now.Format(time.RFC3339),
	}
	s.store.Set(snap)
	out, _ := s.store.Get()
	return out, nil
}
