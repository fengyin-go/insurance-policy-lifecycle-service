// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"insurance/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Product
	CreateProduct(p *model.Product) error
	GetProduct(id string) (*model.Product, error)
	GetProductByCode(code string) (*model.Product, error)
	ListProducts() []*model.Product
	UpdateProduct(p *model.Product) error
	DeleteProduct(id string) error

	// Customer
	CreateCustomer(c *model.Customer) error
	GetCustomer(id string) (*model.Customer, error)
	GetCustomerByIDCard(idCard string) (*model.Customer, error)
	ListCustomers() []*model.Customer
	UpdateCustomer(c *model.Customer) error
	DeleteCustomer(id string) error

	// Agent
	CreateAgent(a *model.Agent) error
	GetAgent(id string) (*model.Agent, error)
	GetAgentByCode(code string) (*model.Agent, error)
	ListAgents() []*model.Agent
	UpdateAgent(a *model.Agent) error
	DeleteAgent(id string) error

	// Policy
	CreatePolicy(p *model.Policy) error
	GetPolicy(id string) (*model.Policy, error)
	GetPolicyByPolicyNo(policyNo string) (*model.Policy, error)
	ListPolicies() []*model.Policy
	ListPoliciesByCustomer(customerID string) []*model.Policy
	ListPoliciesByAgent(agentID string) []*model.Policy
	UpdatePolicy(p *model.Policy) error
	DeletePolicy(id string) error

	// Payment
	CreatePayment(p *model.Payment) error
	GetPayment(id string) (*model.Payment, error)
	ListPayments() []*model.Payment
	ListPaymentsByPolicy(policyID string) []*model.Payment
	CountPaymentsByPolicy(policyID string) int
	SumPaymentsByPolicy(policyID string) int64
	UpdatePayment(p *model.Payment) error
	DeletePayment(id string) error

	// Claim
	CreateClaim(c *model.Claim) error
	GetClaim(id string) (*model.Claim, error)
	GetClaimByClaimNo(claimNo string) (*model.Claim, error)
	ListClaims() []*model.Claim
	ListClaimsByPolicy(policyID string) []*model.Claim
	ListClaimsByCustomer(customerID string) []*model.Claim
	UpdateClaim(c *model.Claim) error
	DeleteClaim(id string) error

	// Commission
	CreateCommission(c *model.Commission) error
	GetCommission(id string) (*model.Commission, error)
	ListCommissions() []*model.Commission
	ListCommissionsByAgent(agentID string) []*model.Commission
	ListCommissionsByPolicy(policyID string) []*model.Commission
	SumCommissionsByAgent(agentID string) int64
	UpdateCommission(c *model.Commission) error
	DeleteCommission(id string) error
}
