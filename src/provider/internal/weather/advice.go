package weather

import (
	"fmt"
	"strings"
)

// Advise 用规则算穿衣建议：纯函数，不调模型，结果可复现、可单测。
func Advise(d Daily) Advice {
	avg := (d.TempMin + d.TempMax) / 2
	level := "舒适"
	outerwear := "长袖"
	switch {
	case d.TempMin <= 0 || avg < 5:
		level, outerwear = "寒冷", "厚外套"
	case avg < 12:
		level, outerwear = "冷", "保暖外套"
	case avg < 20:
		level, outerwear = "凉爽", "薄外套"
	case avg >= 27:
		level, outerwear = "炎热", "短袖"
	}

	items := []string{outerwear}
	reasons := []string{}
	if d.TempMax-d.TempMin >= 8 {
		items = append(items, "早晚添衣")
		reasons = append(reasons, fmt.Sprintf("温差 %.0f°C", d.TempMax-d.TempMin))
	}
	if d.PrecipitationProbability >= 40 {
		items = append(items, "带伞")
		reasons = append(reasons, fmt.Sprintf("降水概率 %.0f%%", d.PrecipitationProbability))
	}
	if d.WindSpeedMax >= 30 {
		items = append(items, "防风")
		reasons = append(reasons, fmt.Sprintf("风速 %.0fkm/h", d.WindSpeedMax))
	}
	if d.UVIndexMax >= 6 {
		items = append(items, "防晒")
		reasons = append(reasons, fmt.Sprintf("紫外线 %.0f", d.UVIndexMax))
	}

	reason := "天气平稳"
	if len(reasons) > 0 {
		reason = strings.Join(reasons, "；")
	}
	text := fmt.Sprintf(
		"今天%s，%.0f~%.0f°C，建议%s。",
		d.Description, d.TempMin, d.TempMax, strings.Join(items, "、"),
	)
	return Advice{Level: level, Items: items, Reason: reason, Text: text}
}
