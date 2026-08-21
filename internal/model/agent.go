package model

import (
	"strings"
	"time"
)

type Agent struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Code           string    `json:"code"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	CommissionRate int       `json:"commission_rate"`
	Level          string    `json:"level"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (a *Agent) Validate() error {
	a.Name = strings.TrimSpace(a.Name)
	a.Code = strings.TrimSpace(a.Code)
	a.Phone = strings.TrimSpace(a.Phone)
	a.Email = strings.TrimSpace(a.Email)
	a.Level = strings.TrimSpace(a.Level)
	if a.Name == "" {
		return NewValidationError("name", "代理人姓名不能为空")
	}
	if a.Code == "" {
		return NewValidationError("code", "代理人编码不能为空")
	}
	if a.Phone == "" {
		return NewValidationError("phone", "手机号不能为空")
	}
	if !phoneRegex.MatchString(a.Phone) {
		return NewValidationError("phone", "手机号格式不正确")
	}
	if a.Email != "" && !strings.Contains(a.Email, "@") {
		return NewValidationError("email", "邮箱格式不正确")
	}
	if a.CommissionRate < 0 || a.CommissionRate > 1000 {
		return NewValidationError("commission_rate", "佣金比例范围 0–1000（千分比）")
	}
	if a.Level == "" {
		a.Level = "junior"
	}
	if a.Status == "" {
		a.Status = "active"
	}
	if a.Status != "active" && a.Status != "inactive" {
		return NewValidationError("status", "代理人状态不合法")
	}
	return nil
}

func (a *Agent) CommissionAmount(premium int64) int64 {
	return premium * int64(a.CommissionRate) / 1000
}

type AgentFilter struct {
	Keyword string
	Status  string
	Level   string
}

func (f AgentFilter) Match(a *Agent) bool {
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.Level != "" && a.Level != f.Level {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Name), k) &&
			!strings.Contains(strings.ToLower(a.Code), k) {
			return false
		}
	}
	return true
}
