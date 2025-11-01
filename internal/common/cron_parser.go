package common

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CronParser Cron 表达式解析器
// 支持标准 cron 格式: 秒 分 时 日 月 周
// 例如: "0 */5 * * * *" 表示每5分钟执行一次
type CronParser struct {
	expression string
	fields     []string
}

// NewCronParser 创建 Cron 解析器
func NewCronParser(expression string) (*CronParser, error) {
	fields := strings.Fields(expression)
	if len(fields) != 6 && len(fields) != 5 {
		return nil, fmt.Errorf("invalid cron expression: %s (expected 5 or 6 fields)", expression)
	}

	// 如果是5个字段，在前面添加秒字段 "0"
	if len(fields) == 5 {
		fields = append([]string{"0"}, fields...)
	}

	return &CronParser{
		expression: expression,
		fields:     fields,
	}, nil
}

// Next 计算下次执行时间
func (p *CronParser) Next(from time.Time) (time.Time, error) {
	// 向上取整到下一秒
	t := from.Truncate(time.Second).Add(time.Second)

	// 最多尝试 366 天（处理闰年）
	for i := 0; i < 366*24*60*60; i++ {
		if p.matches(t) {
			return t, nil
		}
		t = t.Add(time.Second)
	}

	return time.Time{}, fmt.Errorf("no matching time found in next year")
}

// matches 检查时间是否匹配 cron 表达式
func (p *CronParser) matches(t time.Time) bool {
	// 秒 (0-59)
	if !p.matchField(p.fields[0], t.Second(), 0, 59) {
		return false
	}

	// 分钟 (0-59)
	if !p.matchField(p.fields[1], t.Minute(), 0, 59) {
		return false
	}

	// 小时 (0-23)
	if !p.matchField(p.fields[2], t.Hour(), 0, 23) {
		return false
	}

	// 日期 (1-31)
	if !p.matchField(p.fields[3], t.Day(), 1, 31) {
		return false
	}

	// 月份 (1-12)
	if !p.matchField(p.fields[4], int(t.Month()), 1, 12) {
		return false
	}

	// 星期 (0-6, 0=Sunday)
	weekday := int(t.Weekday())
	if !p.matchField(p.fields[5], weekday, 0, 6) {
		return false
	}

	return true
}

// matchField 检查单个字段是否匹配
func (p *CronParser) matchField(field string, value, min, max int) bool {
	// 通配符 *
	if field == "*" {
		return true
	}

	// 列表 1,2,3
	if strings.Contains(field, ",") {
		for _, part := range strings.Split(field, ",") {
			if p.matchField(part, value, min, max) {
				return true
			}
		}
		return false
	}

	// 范围 1-5
	if strings.Contains(field, "-") {
		parts := strings.Split(field, "-")
		if len(parts) == 2 {
			start, err1 := strconv.Atoi(parts[0])
			end, err2 := strconv.Atoi(parts[1])
			if err1 == nil && err2 == nil {
				return value >= start && value <= end
			}
		}
		return false
	}

	// 步长 */5 或 1-10/2
	if strings.Contains(field, "/") {
		parts := strings.Split(field, "/")
		if len(parts) != 2 {
			return false
		}

		step, err := strconv.Atoi(parts[1])
		if err != nil || step <= 0 {
			return false
		}

		// */5 的情况
		if parts[0] == "*" {
			return value%step == min%step
		}

		// 1-10/2 的情况
		if strings.Contains(parts[0], "-") {
			rangeParts := strings.Split(parts[0], "-")
			if len(rangeParts) == 2 {
				start, err1 := strconv.Atoi(rangeParts[0])
				end, err2 := strconv.Atoi(rangeParts[1])
				if err1 == nil && err2 == nil {
					if value < start || value > end {
						return false
					}
					return (value-start)%step == 0
				}
			}
		}

		return false
	}

	// 精确匹配
	num, err := strconv.Atoi(field)
	if err != nil {
		return false
	}
	return value == num
}

// Validate 验证 cron 表达式
func (p *CronParser) Validate() error {
	if len(p.fields) != 6 {
		return fmt.Errorf("invalid cron expression: expected 6 fields")
	}

	// 验证每个字段
	fieldNames := []string{"second", "minute", "hour", "day", "month", "weekday"}
	ranges := [][2]int{{0, 59}, {0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 6}}

	for i, field := range p.fields {
		if err := p.validateField(field, fieldNames[i], ranges[i][0], ranges[i][1]); err != nil {
			return err
		}
	}

	return nil
}

// validateField 验证单个字段
func (p *CronParser) validateField(field, name string, min, max int) error {
	if field == "*" {
		return nil
	}

	// 验证列表
	if strings.Contains(field, ",") {
		for _, part := range strings.Split(field, ",") {
			if err := p.validateField(part, name, min, max); err != nil {
				return err
			}
		}
		return nil
	}

	// 验证步长
	if strings.Contains(field, "/") {
		parts := strings.Split(field, "/")
		if len(parts) != 2 {
			return fmt.Errorf("invalid %s field: %s", name, field)
		}

		step, err := strconv.Atoi(parts[1])
		if err != nil || step <= 0 {
			return fmt.Errorf("invalid step in %s field: %s", name, parts[1])
		}

		if parts[0] != "*" {
			return p.validateField(parts[0], name, min, max)
		}
		return nil
	}

	// 验证范围
	if strings.Contains(field, "-") {
		parts := strings.Split(field, "-")
		if len(parts) != 2 {
			return fmt.Errorf("invalid range in %s field: %s", name, field)
		}

		start, err1 := strconv.Atoi(parts[0])
		end, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return fmt.Errorf("invalid range values in %s field: %s", name, field)
		}

		if start < min || start > max || end < min || end > max {
			return fmt.Errorf("%s field value out of range [%d-%d]: %s", name, min, max, field)
		}

		if start > end {
			return fmt.Errorf("invalid range in %s field: start > end", name)
		}

		return nil
	}

	// 验证数字
	num, err := strconv.Atoi(field)
	if err != nil {
		return fmt.Errorf("invalid %s field: %s", name, field)
	}

	if num < min || num > max {
		return fmt.Errorf("%s field value out of range [%d-%d]: %d", name, min, max, num)
	}

	return nil
}

// String 返回 cron 表达式
func (p *CronParser) String() string {
	return p.expression
}
