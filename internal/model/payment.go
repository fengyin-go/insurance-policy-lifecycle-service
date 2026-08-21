package model

import (
	"strings"
	"time"
)

const (
	PaymentMethodBank   = "bank"
	PaymentMethodAlipay = "alipay"
	PaymentMethodWechat = "wechat"
	PaymentMethodCash   = "cash"

	PaymentStatusSuccess  = "success"
	PaymentStatusFailed   = "failed"
	PaymentStatusRefunded = "refunded"
	PaymentStatusPending  = "pending"
)

type Payment struct {
	ID          string    `json:"id"`
	PolicyID    string    `json:"policy_id"`
	Amount      int64     `json:"amount"`
	PayDate     string    `json:"pay_date"`
	Method      string    `json:"method"`
	Transaction string    `json:"transaction"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (p *Payment) Validate() error {
	p.PayDate = strings.TrimSpace(p.PayDate)
	p.Method = strings.TrimSpace(p.Method)
	p.Transaction = strings.TrimSpace(p.Transaction)
	if p.PolicyID == "" {
		return NewValidationError("policy_id", "关联保单不能为空")
	}
	if p.Amount <= 0 {
		return NewValidationError("amount", "缴费金额必须大于 0")
	}
	if p.PayDate == "" {
		return NewValidationError("pay_date", "缴费日期不能为空")
	}
	if _, err := time.Parse("2006-01-02", p.PayDate); err != nil {
		return NewValidationError("pay_date", "缴费日期格式应为 YYYY-MM-DD")
	}
	if p.Method == "" {
		return NewValidationError("method", "缴费方式不能为空")
	}
	validMethod := false
	for _, m := range []string{PaymentMethodBank, PaymentMethodAlipay, PaymentMethodWechat, PaymentMethodCash} {
		if p.Method == m {
			validMethod = true
			break
		}
	}
	if !validMethod {
		return NewValidationError("method", "缴费方式不合法")
	}
	if p.Status == "" {
		p.Status = PaymentStatusPending
	}
	if p.Status != PaymentStatusSuccess && p.Status != PaymentStatusFailed &&
		p.Status != PaymentStatusRefunded && p.Status != PaymentStatusPending {
		return NewValidationError("status", "缴费状态不合法")
	}
	return nil
}

func (p *Payment) IsSuccess() bool {
	return p.Status == PaymentStatusSuccess
}

type PaymentFilter struct {
	PolicyID   string
	Status     string
	Method     string
	PayDateGte string
	PayDateLte string
}

func (f PaymentFilter) Match(p *Payment) bool {
	if f.PolicyID != "" && p.PolicyID != f.PolicyID {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.Method != "" && p.Method != f.Method {
		return false
	}
	if f.PayDateGte != "" && p.PayDate < f.PayDateGte {
		return false
	}
	if f.PayDateLte != "" && p.PayDate > f.PayDateLte {
		return false
	}
	return true
}
