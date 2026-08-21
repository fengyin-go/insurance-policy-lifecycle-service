package model

import (
	"regexp"
	"strings"
	"time"
)

var policyNoRegex = regexp.MustCompile(`^P\d{10,}$`)

const (
	PolicyStatusPending     = "pending"
	PolicyStatusActive      = "active"
	PolicyStatusLapsed      = "lapsed"
	PolicyStatusExpired     = "expired"
	PolicyStatusSurrendered = "surrendered"
)

var policyTransitions = map[string]map[string]bool{
	PolicyStatusPending:     {PolicyStatusActive: true, PolicyStatusSurrendered: true},
	PolicyStatusActive:      {PolicyStatusLapsed: true, PolicyStatusExpired: true, PolicyStatusSurrendered: true},
	PolicyStatusLapsed:      {},
	PolicyStatusExpired:     {},
	PolicyStatusSurrendered: {},
}

func PolicyCanTransition(from, to string) bool {
	if m, ok := policyTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Policy struct {
	ID          string    `json:"id"`
	PolicyNo    string    `json:"policy_no"`
	ProductID   string    `json:"product_id"`
	CustomerID  string    `json:"customer_id"`
	AgentID     string    `json:"agent_id"`
	Beneficiary string    `json:"beneficiary"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date"`
	Premium     int64     `json:"premium"`
	PaidAmount  int64     `json:"paid_amount"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (p *Policy) Validate() error {
	p.PolicyNo = strings.TrimSpace(p.PolicyNo)
	p.Beneficiary = strings.TrimSpace(p.Beneficiary)
	p.StartDate = strings.TrimSpace(p.StartDate)
	p.EndDate = strings.TrimSpace(p.EndDate)
	if p.PolicyNo == "" {
		return NewValidationError("policy_no", "保单号不能为空")
	}
	if !policyNoRegex.MatchString(p.PolicyNo) {
		return NewValidationError("policy_no", "保单号格式不正确，应以 P 开头后跟至少 10 位数字")
	}
	if p.ProductID == "" {
		return NewValidationError("product_id", "关联险种不能为空")
	}
	if p.CustomerID == "" {
		return NewValidationError("customer_id", "关联投保人不能为空")
	}
	if p.AgentID == "" {
		return NewValidationError("agent_id", "关联代理人不能为空")
	}
	if p.Beneficiary == "" {
		return NewValidationError("beneficiary", "受益人不能为空")
	}
	if p.StartDate == "" {
		return NewValidationError("start_date", "生效日期不能为空")
	}
	if _, err := time.Parse("2006-01-02", p.StartDate); err != nil {
		return NewValidationError("start_date", "生效日期格式应为 YYYY-MM-DD")
	}
	if p.EndDate == "" {
		return NewValidationError("end_date", "失效日期不能为空")
	}
	if _, err := time.Parse("2006-01-02", p.EndDate); err != nil {
		return NewValidationError("end_date", "失效日期格式应为 YYYY-MM-DD")
	}
	start, _ := time.Parse("2006-01-02", p.StartDate)
	end, _ := time.Parse("2006-01-02", p.EndDate)
	if !end.After(start) {
		return NewValidationError("end_date", "失效日期必须晚于生效日期")
	}
	if p.Premium < 0 {
		return NewValidationError("premium", "保费不能为负数")
	}
	if p.PaidAmount < 0 {
		return NewValidationError("paid_amount", "已缴金额不能为负数")
	}
	if p.Status == "" {
		p.Status = PolicyStatusPending
	}
	validStatus := false
	for _, s := range []string{PolicyStatusPending, PolicyStatusActive, PolicyStatusLapsed, PolicyStatusExpired, PolicyStatusSurrendered} {
		if p.Status == s {
			validStatus = true
			break
		}
	}
	if !validStatus {
		return NewValidationError("status", "保单状态不合法")
	}
	return nil
}

func (p *Policy) IsFullyPaid() bool {
	return p.PaidAmount >= p.Premium
}

func (p *Policy) StatusName() string {
	switch p.Status {
	case PolicyStatusPending:
		return "待生效"
	case PolicyStatusActive:
		return "生效中"
	case PolicyStatusLapsed:
		return "失效"
	case PolicyStatusExpired:
		return "到期"
	case PolicyStatusSurrendered:
		return "退保"
	default:
		return "未知"
	}
}

type PolicyFilter struct {
	ProductID    string
	CustomerID   string
	AgentID      string
	Status       string
	Keyword      string
	StartDateGte string
	StartDateLte string
}

func (f PolicyFilter) Match(p *Policy) bool {
	if f.ProductID != "" && p.ProductID != f.ProductID {
		return false
	}
	if f.CustomerID != "" && p.CustomerID != f.CustomerID {
		return false
	}
	if f.AgentID != "" && p.AgentID != f.AgentID {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.PolicyNo), k) &&
			!strings.Contains(strings.ToLower(p.Beneficiary), k) {
			return false
		}
	}
	if f.StartDateGte != "" && p.StartDate < f.StartDateGte {
		return false
	}
	if f.StartDateLte != "" && p.StartDate > f.StartDateLte {
		return false
	}
	return true
}
