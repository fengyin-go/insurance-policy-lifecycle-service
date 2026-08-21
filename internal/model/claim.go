package model

import (
	"regexp"
	"strings"
	"time"
)

var claimNoRegex = regexp.MustCompile(`^C\d{10,}$`)

const (
	ClaimStatusSubmitted = "submitted"
	ClaimStatusReviewing = "reviewing"
	ClaimStatusApproved  = "approved"
	ClaimStatusRejected  = "rejected"
	ClaimStatusSettled   = "settled"
)

var claimTransitions = map[string]map[string]bool{
	ClaimStatusSubmitted: {ClaimStatusReviewing: true},
	ClaimStatusReviewing: {ClaimStatusApproved: true, ClaimStatusRejected: true},
	ClaimStatusApproved:  {ClaimStatusSettled: true},
	ClaimStatusRejected:  {},
	ClaimStatusSettled:   {},
}

func ClaimCanTransition(from, to string) bool {
	if m, ok := claimTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Claim struct {
	ID           string    `json:"id"`
	ClaimNo      string    `json:"claim_no"`
	PolicyID     string    `json:"policy_id"`
	CustomerID   string    `json:"customer_id"`
	Amount       int64     `json:"amount"`
	Reason       string    `json:"reason"`
	Status       string    `json:"status"`
	ReviewRemark string    `json:"review_remark"`
	ReviewerID   string    `json:"reviewer_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (c *Claim) Validate() error {
	c.ClaimNo = strings.TrimSpace(c.ClaimNo)
	c.Reason = strings.TrimSpace(c.Reason)
	c.ReviewRemark = strings.TrimSpace(c.ReviewRemark)
	c.ReviewerID = strings.TrimSpace(c.ReviewerID)
	if c.ClaimNo == "" {
		return NewValidationError("claim_no", "理赔单号不能为空")
	}
	if !claimNoRegex.MatchString(c.ClaimNo) {
		return NewValidationError("claim_no", "理赔单号格式不正确，应以 C 开头后跟至少 10 位数字")
	}
	if c.PolicyID == "" {
		return NewValidationError("policy_id", "关联保单不能为空")
	}
	if c.CustomerID == "" {
		return NewValidationError("customer_id", "关联投保人不能为空")
	}
	if c.Amount <= 0 {
		return NewValidationError("amount", "理赔金额必须大于 0")
	}
	if c.Reason == "" {
		return NewValidationError("reason", "理赔原因不能为空")
	}
	if c.Status == "" {
		c.Status = ClaimStatusSubmitted
	}
	validStatus := false
	for _, s := range []string{ClaimStatusSubmitted, ClaimStatusReviewing, ClaimStatusApproved, ClaimStatusRejected, ClaimStatusSettled} {
		if c.Status == s {
			validStatus = true
			break
		}
	}
	if !validStatus {
		return NewValidationError("status", "理赔状态不合法")
	}
	return nil
}

func (c *Claim) StatusName() string {
	switch c.Status {
	case ClaimStatusSubmitted:
		return "已提交"
	case ClaimStatusReviewing:
		return "审核中"
	case ClaimStatusApproved:
		return "已通过"
	case ClaimStatusRejected:
		return "已驳回"
	case ClaimStatusSettled:
		return "已结案"
	default:
		return "未知"
	}
}

type ClaimFilter struct {
	PolicyID   string
	CustomerID string
	Status     string
	Keyword    string
	AmountGte  int64
	AmountLte  int64
}

func (f ClaimFilter) Match(c *Claim) bool {
	if f.PolicyID != "" && c.PolicyID != f.PolicyID {
		return false
	}
	if f.CustomerID != "" && c.CustomerID != f.CustomerID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.AmountGte > 0 && c.Amount < f.AmountGte {
		return false
	}
	if f.AmountLte > 0 && c.Amount > f.AmountLte {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.ClaimNo), k) &&
			!strings.Contains(strings.ToLower(c.Reason), k) {
			return false
		}
	}
	return true
}
