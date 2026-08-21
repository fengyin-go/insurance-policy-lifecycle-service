package model

import (
	"time"
)

const (
	CommissionStatusPending   = "pending"
	CommissionStatusSettled   = "settled"
	CommissionStatusCancelled = "cancelled"
)

type Commission struct {
	ID        string     `json:"id"`
	AgentID   string     `json:"agent_id"`
	PolicyID  string     `json:"policy_id"`
	Amount    int64      `json:"amount"`
	Status    string     `json:"status"`
	SettledAt *time.Time `json:"settled_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (c *Commission) Validate() error {
	if c.AgentID == "" {
		return NewValidationError("agent_id", "关联代理人不能为空")
	}
	if c.PolicyID == "" {
		return NewValidationError("policy_id", "关联保单不能为空")
	}
	if c.Amount < 0 {
		return NewValidationError("amount", "佣金金额不能为负数")
	}
	if c.Status == "" {
		c.Status = CommissionStatusPending
	}
	if c.Status != CommissionStatusPending && c.Status != CommissionStatusSettled && c.Status != CommissionStatusCancelled {
		return NewValidationError("status", "佣金状态不合法")
	}
	return nil
}

func (c *Commission) IsSettled() bool {
	return c.Status == CommissionStatusSettled
}

type CommissionFilter struct {
	AgentID  string
	PolicyID string
	Status   string
}

func (f CommissionFilter) Match(c *Commission) bool {
	if f.AgentID != "" && c.AgentID != f.AgentID {
		return false
	}
	if f.PolicyID != "" && c.PolicyID != f.PolicyID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	return true
}
