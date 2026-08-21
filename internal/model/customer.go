package model

import (
	"regexp"
	"strings"
	"time"
)

var (
	idCardRegex = regexp.MustCompile(`^\d{6}(18|19|20)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[\dXx]$`)
	phoneRegex  = regexp.MustCompile(`^1[3-9]\d{9}$`)
)

const (
	CustomerGenderMale   = "male"
	CustomerGenderFemale = "female"
	CustomerGenderOther  = "other"
)

type Customer struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	IDCard      string    `json:"id_card"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	Gender      string    `json:"gender"`
	BirthDate   string    `json:"birth_date"`
	Address     string    `json:"address"`
	Occupation  string    `json:"occupation"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c *Customer) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.IDCard = strings.TrimSpace(c.IDCard)
	c.Phone = strings.TrimSpace(c.Phone)
	c.Email = strings.TrimSpace(c.Email)
	c.Gender = strings.TrimSpace(c.Gender)
	c.BirthDate = strings.TrimSpace(c.BirthDate)
	c.Address = strings.TrimSpace(c.Address)
	c.Occupation = strings.TrimSpace(c.Occupation)
	if c.Name == "" {
		return NewValidationError("name", "投保人姓名不能为空")
	}
	if len(c.Name) > 100 {
		return NewValidationError("name", "投保人姓名过长，最多 100 字符")
	}
	if c.IDCard == "" {
		return NewValidationError("id_card", "身份证号不能为空")
	}
	if !idCardRegex.MatchString(c.IDCard) {
		return NewValidationError("id_card", "身份证号格式不正确")
	}
	if c.Phone == "" {
		return NewValidationError("phone", "手机号不能为空")
	}
	if !phoneRegex.MatchString(c.Phone) {
		return NewValidationError("phone", "手机号格式不正确")
	}
	if c.Email != "" && !strings.Contains(c.Email, "@") {
		return NewValidationError("email", "邮箱格式不正确")
	}
	if c.Gender == "" {
		return NewValidationError("gender", "性别不能为空")
	}
	validGender := false
	for _, g := range []string{CustomerGenderMale, CustomerGenderFemale, CustomerGenderOther} {
		if c.Gender == g {
			validGender = true
			break
		}
	}
	if !validGender {
		return NewValidationError("gender", "性别不合法")
	}
	if c.BirthDate == "" {
		return NewValidationError("birth_date", "出生日期不能为空")
	}
	if _, err := time.Parse("2006-01-02", c.BirthDate); err != nil {
		return NewValidationError("birth_date", "出生日期格式应为 YYYY-MM-DD")
	}
	return nil
}

func (c *Customer) GenderName() string {
	switch c.Gender {
	case CustomerGenderMale:
		return "男"
	case CustomerGenderFemale:
		return "女"
	default:
		return "其他"
	}
}

type CustomerFilter struct {
	Keyword string
	Gender  string
	Phone   string
}

func (f CustomerFilter) Match(c *Customer) bool {
	if f.Gender != "" && c.Gender != f.Gender {
		return false
	}
	if f.Phone != "" && c.Phone != f.Phone {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) &&
			!strings.Contains(c.Phone, k) &&
			!strings.Contains(strings.ToLower(c.IDCard), k) {
			return false
		}
	}
	return true
}
