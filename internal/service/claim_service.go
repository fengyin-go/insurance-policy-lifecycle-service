package service

import (
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/internal/store"
	"insurance/pkg/idgen"
)

func (s *Service) CreateClaim(input model.Claim) (*model.Claim, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	policy, err := s.store.GetPolicy(input.PolicyID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("policy_id", "关联保单不存在")
		}
		return nil, err
	}
	if policy.Status != model.PolicyStatusActive {
		return nil, model.NewValidationError("policy_id", "只有生效中的保单可申请理赔")
	}
	product, err := s.store.GetProduct(policy.ProductID)
	if err != nil {
		return nil, model.NewValidationError("policy_id", "关联险种信息异常")
	}
	if input.Amount > product.Coverage {
		return nil, model.NewValidationError("amount", "理赔金额不能超过保单保额")
	}
	customer, err := s.store.GetCustomer(input.CustomerID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("customer_id", "关联投保人不存在")
		}
		return nil, err
	}
	if policy.CustomerID != customer.ID {
		return nil, model.NewValidationError("customer_id", "理赔申请人与保单投保人不一致")
	}
	now := time.Now()
	c := &model.Claim{
		ID:         idgen.Hex(),
		ClaimNo:    input.ClaimNo,
		PolicyID:   input.PolicyID,
		CustomerID: input.CustomerID,
		Amount:     input.Amount,
		Reason:     input.Reason,
		Status:     model.ClaimStatusSubmitted,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.store.CreateClaim(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetClaim(id string) (*model.Claim, error) {
	return s.store.GetClaim(id)
}

func (s *Service) ListClaims(filter model.ClaimFilter, page, size int) ([]*model.Claim, int, error) {
	all := s.store.ListClaims()
	matched := make([]*model.Claim, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Claim{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateClaimStatus(id string, newStatus, remark, reviewerID string) (*model.Claim, error) {
	c, err := s.store.GetClaim(id)
	if err != nil {
		return nil, err
	}
	if !model.ClaimCanTransition(c.Status, newStatus) {
		return nil, model.NewValidationError("status", "理赔状态不允许从 "+c.Status+" 变更为 "+newStatus)
	}
	c.Status = newStatus
	c.ReviewRemark = remark
	c.ReviewerID = reviewerID
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateClaim(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteClaim(id string) error {
	return s.store.DeleteClaim(id)
}
