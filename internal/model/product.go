package model

import (
	"strings"
	"time"
)

const (
	ProductCategoryLife     = "life"
	ProductCategoryHealth   = "health"
	ProductCategoryAccident = "accident"
	ProductCategoryProperty = "property"

	ProductStatusOnSale  = "on_sale"
	ProductStatusOffSale = "off_sale"
)

type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Premium     int64     `json:"premium"`
	Coverage    int64     `json:"coverage"`
	Period      int       `json:"period"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (p *Product) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Code = strings.TrimSpace(p.Code)
	p.Category = strings.TrimSpace(p.Category)
	p.Description = strings.TrimSpace(p.Description)
	if p.Name == "" {
		return NewValidationError("name", "险种名称不能为空")
	}
	if len(p.Name) > 200 {
		return NewValidationError("name", "险种名称过长，最多 200 字符")
	}
	if p.Code == "" {
		return NewValidationError("code", "险种编码不能为空")
	}
	if len(p.Code) > 50 {
		return NewValidationError("code", "险种编码过长，最多 50 字符")
	}
	if p.Category == "" {
		return NewValidationError("category", "险种分类不能为空")
	}
	validCategory := false
	for _, c := range []string{ProductCategoryLife, ProductCategoryHealth, ProductCategoryAccident, ProductCategoryProperty} {
		if p.Category == c {
			validCategory = true
			break
		}
	}
	if !validCategory {
		return NewValidationError("category", "险种分类不合法")
	}
	if p.Premium < 0 {
		return NewValidationError("premium", "保费不能为负数")
	}
	if p.Coverage < 0 {
		return NewValidationError("coverage", "保额不能为负数")
	}
	if p.Period <= 0 {
		return NewValidationError("period", "保障期限必须大于 0")
	}
	if p.Status == "" {
		p.Status = ProductStatusOnSale
	}
	if p.Status != ProductStatusOnSale && p.Status != ProductStatusOffSale {
		return NewValidationError("status", "险种状态不合法")
	}
	return nil
}

func (p *Product) IsOnSale() bool {
	return p.Status == ProductStatusOnSale
}

func (p *Product) CategoryName() string {
	switch p.Category {
	case ProductCategoryLife:
		return "寿险"
	case ProductCategoryHealth:
		return "健康险"
	case ProductCategoryAccident:
		return "意外险"
	case ProductCategoryProperty:
		return "财产险"
	default:
		return "未知"
	}
}

type ProductFilter struct {
	Category   string
	Status     string
	Keyword    string
	MinPremium int64
	MaxPremium int64
}

func (f ProductFilter) Match(p *Product) bool {
	if f.Category != "" && p.Category != f.Category {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.MinPremium > 0 && p.Premium < f.MinPremium {
		return false
	}
	if f.MaxPremium > 0 && p.Premium > f.MaxPremium {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) &&
			!strings.Contains(strings.ToLower(p.Code), k) &&
			!strings.Contains(strings.ToLower(p.Description), k) {
			return false
		}
	}
	return true
}
