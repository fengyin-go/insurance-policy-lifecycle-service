package store

import (
	"testing"

	"insurance/internal/model"
)

func TestMemoryStoreProduct(t *testing.T) {
	s := NewMemoryStore()
	p := &model.Product{ID: "p1", Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale}
	if err := s.CreateProduct(p); err != nil {
		t.Fatalf("create product: %v", err)
	}
	got, err := s.GetProduct("p1")
	if err != nil {
		t.Fatalf("get product: %v", err)
	}
	if got.Code != "L001" {
		t.Errorf("product code = %s, want L001", got.Code)
	}
	if _, err := s.GetProduct("notexist"); err != ErrNotFound {
		t.Errorf("get notexist = %v, want ErrNotFound", err)
	}
	p2 := &model.Product{ID: "p2", Name: "寿险B", Code: "L001", Category: model.ProductCategoryLife, Premium: 200000, Coverage: 1000000, Period: 20, Status: model.ProductStatusOnSale}
	if err := s.CreateProduct(p2); err != ErrConflict {
		t.Errorf("duplicate code = %v, want ErrConflict", err)
	}
	list := s.ListProducts()
	if len(list) != 1 {
		t.Errorf("list len = %d, want 1", len(list))
	}
	p.Name = "寿险A-改"
	if err := s.UpdateProduct(p); err != nil {
		t.Fatalf("update product: %v", err)
	}
	if err := s.DeleteProduct("p1"); err != nil {
		t.Fatalf("delete product: %v", err)
	}
	if _, err := s.GetProduct("p1"); err != ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreProductByCode(t *testing.T) {
	s := NewMemoryStore()
	p := &model.Product{ID: "p1", Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale}
	_ = s.CreateProduct(p)
	got, err := s.GetProductByCode("L001")
	if err != nil {
		t.Fatalf("get by code: %v", err)
	}
	if got.ID != "p1" {
		t.Errorf("id = %s, want p1", got.ID)
	}
	if _, err := s.GetProductByCode("notexist"); err != ErrNotFound {
		t.Errorf("notexist = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreProductUpdateConflict(t *testing.T) {
	s := NewMemoryStore()
	p1 := &model.Product{ID: "p1", Name: "A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale}
	p2 := &model.Product{ID: "p2", Name: "B", Code: "L002", Category: model.ProductCategoryLife, Premium: 200000, Coverage: 1000000, Period: 20, Status: model.ProductStatusOnSale}
	_ = s.CreateProduct(p1)
	_ = s.CreateProduct(p2)
	p2.Code = "L001"
	if err := s.UpdateProduct(p2); err != ErrConflict {
		t.Errorf("update conflict = %v, want ErrConflict", err)
	}
}

func TestMemoryStoreCustomer(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Customer{ID: "c1", Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"}
	if err := s.CreateCustomer(c); err != nil {
		t.Fatalf("create customer: %v", err)
	}
	got, err := s.GetCustomer("c1")
	if err != nil {
		t.Fatalf("get customer: %v", err)
	}
	if got.Name != "张三" {
		t.Errorf("customer name = %s, want 张三", got.Name)
	}
	if _, err := s.GetCustomerByIDCard("110101199001011234"); err != nil {
		t.Fatalf("get by idcard: %v", err)
	}
	c2 := &model.Customer{ID: "c2", Name: "李四", IDCard: "110101199001011234", Phone: "13800138001", Gender: model.CustomerGenderFemale, BirthDate: "1990-01-02", Address: "上海"}
	if err := s.CreateCustomer(c2); err != ErrConflict {
		t.Errorf("duplicate idcard = %v, want ErrConflict", err)
	}
	if err := s.DeleteCustomer("c1"); err != nil {
		t.Fatalf("delete customer: %v", err)
	}
}

func TestMemoryStoreCustomerUpdateConflict(t *testing.T) {
	s := NewMemoryStore()
	c1 := &model.Customer{ID: "c1", Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"}
	c2 := &model.Customer{ID: "c2", Name: "李四", IDCard: "110101199001011235", Phone: "13800138001", Gender: model.CustomerGenderFemale, BirthDate: "1990-01-02", Address: "上海"}
	_ = s.CreateCustomer(c1)
	_ = s.CreateCustomer(c2)
	c2.IDCard = "110101199001011234"
	if err := s.UpdateCustomer(c2); err != ErrConflict {
		t.Errorf("update conflict = %v, want ErrConflict", err)
	}
}

func TestMemoryStoreAgent(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Agent{ID: "a1", Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50}
	if err := s.CreateAgent(a); err != nil {
		t.Fatalf("create agent: %v", err)
	}
	got, err := s.GetAgent("a1")
	if err != nil {
		t.Fatalf("get agent: %v", err)
	}
	if got.Code != "A001" {
		t.Errorf("agent code = %s, want A001", got.Code)
	}
	a2 := &model.Agent{ID: "a2", Name: "李代理", Code: "A001", Phone: "13900139001", CommissionRate: 30}
	if err := s.CreateAgent(a2); err != ErrConflict {
		t.Errorf("duplicate code = %v, want ErrConflict", err)
	}
	if err := s.DeleteAgent("a1"); err != nil {
		t.Fatalf("delete agent: %v", err)
	}
}

func TestMemoryStoreAgentByCode(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Agent{ID: "a1", Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50}
	_ = s.CreateAgent(a)
	got, err := s.GetAgentByCode("A001")
	if err != nil {
		t.Fatalf("get by code: %v", err)
	}
	if got.ID != "a1" {
		t.Errorf("id = %s, want a1", got.ID)
	}
}

func TestMemoryStorePolicy(t *testing.T) {
	s := NewMemoryStore()
	p := &model.Policy{ID: "pol1", PolicyNo: "P2024000001", ProductID: "p1", CustomerID: "c1", AgentID: "a1", Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000, Status: model.PolicyStatusPending}
	if err := s.CreatePolicy(p); err != nil {
		t.Fatalf("create policy: %v", err)
	}
	got, err := s.GetPolicyByPolicyNo("P2024000001")
	if err != nil {
		t.Fatalf("get by policy_no: %v", err)
	}
	if got.ID != "pol1" {
		t.Errorf("policy id = %s, want pol1", got.ID)
	}
	p2 := &model.Policy{ID: "pol2", PolicyNo: "P2024000001", ProductID: "p2", CustomerID: "c2", AgentID: "a2", Beneficiary: "李四", StartDate: "2024-02-01", EndDate: "2025-02-01", Premium: 200000, Status: model.PolicyStatusPending}
	if err := s.CreatePolicy(p2); err != ErrConflict {
		t.Errorf("duplicate policy_no = %v, want ErrConflict", err)
	}
	if err := s.DeletePolicy("pol1"); err != nil {
		t.Fatalf("delete policy: %v", err)
	}
}

func TestMemoryStorePolicyByCustomer(t *testing.T) {
	s := NewMemoryStore()
	p1 := &model.Policy{ID: "pol1", PolicyNo: "P2024000001", ProductID: "p1", CustomerID: "c1", AgentID: "a1", Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000, Status: model.PolicyStatusPending}
	p2 := &model.Policy{ID: "pol2", PolicyNo: "P2024000002", ProductID: "p2", CustomerID: "c1", AgentID: "a2", Beneficiary: "李四", StartDate: "2024-02-01", EndDate: "2025-02-01", Premium: 200000, Status: model.PolicyStatusPending}
	_ = s.CreatePolicy(p1)
	_ = s.CreatePolicy(p2)
	list := s.ListPoliciesByCustomer("c1")
	if len(list) != 2 {
		t.Errorf("by customer = %d, want 2", len(list))
	}
}

func TestMemoryStorePolicyByAgent(t *testing.T) {
	s := NewMemoryStore()
	p1 := &model.Policy{ID: "pol1", PolicyNo: "P2024000001", ProductID: "p1", CustomerID: "c1", AgentID: "a1", Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000, Status: model.PolicyStatusPending}
	_ = s.CreatePolicy(p1)
	list := s.ListPoliciesByAgent("a1")
	if len(list) != 1 {
		t.Errorf("by agent = %d, want 1", len(list))
	}
}

func TestMemoryStorePayment(t *testing.T) {
	s := NewMemoryStore()
	p := &model.Payment{ID: "pay1", PolicyID: "pol1", Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess}
	if err := s.CreatePayment(p); err != nil {
		t.Fatalf("create payment: %v", err)
	}
	list := s.ListPaymentsByPolicy("pol1")
	if len(list) != 1 {
		t.Errorf("payments by policy = %d, want 1", len(list))
	}
	cnt := s.CountPaymentsByPolicy("pol1")
	if cnt != 1 {
		t.Errorf("count = %d, want 1", cnt)
	}
	sum := s.SumPaymentsByPolicy("pol1")
	if sum != 100000 {
		t.Errorf("sum = %d, want 100000", sum)
	}
	if err := s.DeletePayment("pay1"); err != nil {
		t.Fatalf("delete payment: %v", err)
	}
}

func TestMemoryStorePaymentSumExcludesFailed(t *testing.T) {
	s := NewMemoryStore()
	p1 := &model.Payment{ID: "pay1", PolicyID: "pol1", Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess}
	p2 := &model.Payment{ID: "pay2", PolicyID: "pol1", Amount: 50000, PayDate: "2024-02-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusFailed}
	_ = s.CreatePayment(p1)
	_ = s.CreatePayment(p2)
	sum := s.SumPaymentsByPolicy("pol1")
	if sum != 100000 {
		t.Errorf("sum = %d, want 100000", sum)
	}
}

func TestMemoryStoreClaim(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Claim{ID: "cl1", ClaimNo: "C2024000001", PolicyID: "pol1", CustomerID: "c1", Amount: 50000, Reason: "意外", Status: model.ClaimStatusSubmitted}
	if err := s.CreateClaim(c); err != nil {
		t.Fatalf("create claim: %v", err)
	}
	got, err := s.GetClaimByClaimNo("C2024000001")
	if err != nil {
		t.Fatalf("get by claim_no: %v", err)
	}
	if got.ID != "cl1" {
		t.Errorf("claim id = %s, want cl1", got.ID)
	}
	c2 := &model.Claim{ID: "cl2", ClaimNo: "C2024000001", PolicyID: "pol2", CustomerID: "c2", Amount: 30000, Reason: "疾病", Status: model.ClaimStatusSubmitted}
	if err := s.CreateClaim(c2); err != ErrConflict {
		t.Errorf("duplicate claim_no = %v, want ErrConflict", err)
	}
	if err := s.DeleteClaim("cl1"); err != nil {
		t.Fatalf("delete claim: %v", err)
	}
}

func TestMemoryStoreClaimByPolicy(t *testing.T) {
	s := NewMemoryStore()
	c1 := &model.Claim{ID: "cl1", ClaimNo: "C2024000001", PolicyID: "pol1", CustomerID: "c1", Amount: 50000, Reason: "意外", Status: model.ClaimStatusSubmitted}
	c2 := &model.Claim{ID: "cl2", ClaimNo: "C2024000002", PolicyID: "pol1", CustomerID: "c1", Amount: 30000, Reason: "疾病", Status: model.ClaimStatusSubmitted}
	_ = s.CreateClaim(c1)
	_ = s.CreateClaim(c2)
	list := s.ListClaimsByPolicy("pol1")
	if len(list) != 2 {
		t.Errorf("by policy = %d, want 2", len(list))
	}
}

func TestMemoryStoreClaimByCustomer(t *testing.T) {
	s := NewMemoryStore()
	c1 := &model.Claim{ID: "cl1", ClaimNo: "C2024000001", PolicyID: "pol1", CustomerID: "c1", Amount: 50000, Reason: "意外", Status: model.ClaimStatusSubmitted}
	_ = s.CreateClaim(c1)
	list := s.ListClaimsByCustomer("c1")
	if len(list) != 1 {
		t.Errorf("by customer = %d, want 1", len(list))
	}
}

func TestMemoryStoreCommission(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Commission{ID: "com1", AgentID: "a1", PolicyID: "pol1", Amount: 5000, Status: model.CommissionStatusPending}
	if err := s.CreateCommission(c); err != nil {
		t.Fatalf("create commission: %v", err)
	}
	list := s.ListCommissionsByAgent("a1")
	if len(list) != 1 {
		t.Errorf("commissions by agent = %d, want 1", len(list))
	}
	list2 := s.ListCommissionsByPolicy("pol1")
	if len(list2) != 1 {
		t.Errorf("commissions by policy = %d, want 1", len(list2))
	}
	sum := s.SumCommissionsByAgent("a1")
	if sum != 0 {
		t.Errorf("unsettled sum = %d, want 0", sum)
	}
	c.Status = model.CommissionStatusSettled
	_ = s.UpdateCommission(c)
	sum2 := s.SumCommissionsByAgent("a1")
	if sum2 != 5000 {
		t.Errorf("settled sum = %d, want 5000", sum2)
	}
	if err := s.DeleteCommission("com1"); err != nil {
		t.Fatalf("delete commission: %v", err)
	}
}

func TestMemoryStoreCommissionSumPending(t *testing.T) {
	s := NewMemoryStore()
	c1 := &model.Commission{ID: "com1", AgentID: "a1", PolicyID: "pol1", Amount: 5000, Status: model.CommissionStatusPending}
	c2 := &model.Commission{ID: "com2", AgentID: "a1", PolicyID: "pol2", Amount: 3000, Status: model.CommissionStatusSettled}
	_ = s.CreateCommission(c1)
	_ = s.CreateCommission(c2)
	sum := s.SumCommissionsByAgent("a1")
	if sum != 3000 {
		t.Errorf("sum = %d, want 3000", sum)
	}
}

func TestMemoryStoreNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetProduct("x"); err != ErrNotFound {
		t.Errorf("product = %v, want ErrNotFound", err)
	}
	if _, err := s.GetCustomer("x"); err != ErrNotFound {
		t.Errorf("customer = %v, want ErrNotFound", err)
	}
	if _, err := s.GetAgent("x"); err != ErrNotFound {
		t.Errorf("agent = %v, want ErrNotFound", err)
	}
	if _, err := s.GetPolicy("x"); err != ErrNotFound {
		t.Errorf("policy = %v, want ErrNotFound", err)
	}
	if _, err := s.GetPayment("x"); err != ErrNotFound {
		t.Errorf("payment = %v, want ErrNotFound", err)
	}
	if _, err := s.GetClaim("x"); err != ErrNotFound {
		t.Errorf("claim = %v, want ErrNotFound", err)
	}
	if _, err := s.GetCommission("x"); err != ErrNotFound {
		t.Errorf("commission = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreDeleteNotFound(t *testing.T) {
	s := NewMemoryStore()
	if err := s.DeleteProduct("x"); err != ErrNotFound {
		t.Errorf("product = %v, want ErrNotFound", err)
	}
	if err := s.DeleteCustomer("x"); err != ErrNotFound {
		t.Errorf("customer = %v, want ErrNotFound", err)
	}
	if err := s.DeleteAgent("x"); err != ErrNotFound {
		t.Errorf("agent = %v, want ErrNotFound", err)
	}
	if err := s.DeletePolicy("x"); err != ErrNotFound {
		t.Errorf("policy = %v, want ErrNotFound", err)
	}
	if err := s.DeletePayment("x"); err != ErrNotFound {
		t.Errorf("payment = %v, want ErrNotFound", err)
	}
	if err := s.DeleteClaim("x"); err != ErrNotFound {
		t.Errorf("claim = %v, want ErrNotFound", err)
	}
	if err := s.DeleteCommission("x"); err != ErrNotFound {
		t.Errorf("commission = %v, want ErrNotFound", err)
	}
}
