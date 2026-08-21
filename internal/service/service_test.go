package service

import (
	"testing"

	"insurance/internal/config"
	"insurance/internal/model"
	"insurance/internal/store"
	"insurance/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestCreateProduct(t *testing.T) {
	svc := newTestService()
	p, err := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	if p.ID == "" {
		t.Error("product id empty")
	}
	_, err = svc.CreateProduct(model.Product{Name: "寿险B", Code: "L001", Category: model.ProductCategoryLife, Premium: 200000, Coverage: 1000000, Period: 20, Status: model.ProductStatusOnSale})
	if err == nil {
		t.Error("duplicate code should fail")
	}
	_, err = svc.CreateProduct(model.Product{Name: "", Code: "L002", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	if err == nil {
		t.Error("empty name should fail")
	}
}

func TestCreateCustomer(t *testing.T) {
	svc := newTestService()
	c, err := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	if err != nil {
		t.Fatalf("create customer: %v", err)
	}
	if c.ID == "" {
		t.Error("customer id empty")
	}
	_, err = svc.CreateCustomer(model.Customer{Name: "李四", IDCard: "110101199001011234", Phone: "13800138001", Gender: model.CustomerGenderFemale, BirthDate: "1990-01-02", Address: "上海"})
	if err == nil {
		t.Error("duplicate idcard should fail")
	}
	_, err = svc.CreateCustomer(model.Customer{Name: "王五", IDCard: "110101199001011235", Phone: "13800138", Gender: model.CustomerGenderMale, BirthDate: "1990-01-03", Address: "广州"})
	if err == nil {
		t.Error("invalid phone should fail")
	}
}

func TestCreateAgent(t *testing.T) {
	svc := newTestService()
	a, err := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	if err != nil {
		t.Fatalf("create agent: %v", err)
	}
	if a.ID == "" {
		t.Error("agent id empty")
	}
	_, err = svc.CreateAgent(model.Agent{Name: "李代理", Code: "A001", Phone: "13900139001", CommissionRate: 30})
	if err == nil {
		t.Error("duplicate code should fail")
	}
	_, err = svc.CreateAgent(model.Agent{Name: "赵代理", Code: "A002", Phone: "13900139002", CommissionRate: 1200})
	if err == nil {
		t.Error("commission_rate out of range should fail")
	}
}

func TestCreatePolicyCrossValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: "p1", CustomerID: "c1", AgentID: "a1", Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	if err == nil {
		t.Error("missing product should fail")
	}
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOffSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	_, err = svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	if err == nil {
		t.Error("off_sale product should fail")
	}
	prod.Status = model.ProductStatusOnSale
	_ = svc.store.UpdateProduct(prod)
	pol, err := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	if err != nil {
		t.Fatalf("create policy: %v", err)
	}
	if pol.Status != model.PolicyStatusPending {
		t.Errorf("new policy status = %s, want pending", pol.Status)
	}
	_, err = svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "李四", StartDate: "2024-02-01", EndDate: "2025-02-01", Premium: 200000})
	if err == nil {
		t.Error("duplicate policy_no should fail")
	}
}

func TestPolicyStatusMachine(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	_, err := svc.UpdatePolicyStatus(pol.ID, model.PolicyStatusLapsed)
	if err == nil {
		t.Error("pending->lapsed should fail")
	}
	_, err = svc.UpdatePolicyStatus(pol.ID, model.PolicyStatusActive)
	if err != nil {
		t.Fatalf("pending->active: %v", err)
	}
	_, err = svc.UpdatePolicyStatus(pol.ID, model.PolicyStatusActive)
	if err == nil {
		t.Error("active->active should fail")
	}
	_, err = svc.UpdatePolicyStatus(pol.ID, model.PolicyStatusExpired)
	if err != nil {
		t.Fatalf("active->expired: %v", err)
	}
	_, err = svc.UpdatePolicyStatus(pol.ID, model.PolicyStatusSurrendered)
	if err == nil {
		t.Error("expired->surrendered should fail")
	}
}

func TestPaymentActivatePolicy(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	if pol.Status != model.PolicyStatusPending {
		t.Fatalf("initial status = %s, want pending", pol.Status)
	}
	_, err := svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 50000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	if err != nil {
		t.Fatalf("create payment: %v", err)
	}
	p2, _ := svc.GetPolicy(pol.ID)
	if p2.Status != model.PolicyStatusPending {
		t.Errorf("partial payment status = %s, want pending", p2.Status)
	}
	_, err = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 50000, PayDate: "2024-02-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	if err != nil {
		t.Fatalf("create second payment: %v", err)
	}
	p3, _ := svc.GetPolicy(pol.ID)
	if p3.Status != model.PolicyStatusActive {
		t.Errorf("full payment status = %s, want active", p3.Status)
	}
	_, err = svc.CreatePayment(model.Payment{PolicyID: "notexist", Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	if err == nil {
		t.Error("payment for notexist policy should fail")
	}
	_, err = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 99999, PayDate: "2024-03-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	if err != nil {
		t.Fatalf("extra payment after active should succeed: %v", err)
	}
}

func TestClaimAmountLimit(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	_, err := svc.CreateClaim(model.Claim{ClaimNo: "C2024000001", PolicyID: pol.ID, CustomerID: cust.ID, Amount: 100000, Reason: "意外"})
	if err == nil {
		t.Error("claim on pending policy should fail")
	}
	_, _ = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	_, err = svc.CreateClaim(model.Claim{ClaimNo: "C2024000001", PolicyID: pol.ID, CustomerID: cust.ID, Amount: 600000, Reason: "意外"})
	if err == nil {
		t.Error("claim amount over coverage should fail")
	}
	claim, err := svc.CreateClaim(model.Claim{ClaimNo: "C2024000001", PolicyID: pol.ID, CustomerID: cust.ID, Amount: 400000, Reason: "意外"})
	if err != nil {
		t.Fatalf("create claim: %v", err)
	}
	if claim.Status != model.ClaimStatusSubmitted {
		t.Errorf("claim status = %s, want submitted", claim.Status)
	}
}

func TestClaimStatusMachine(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	_, _ = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	claim, _ := svc.CreateClaim(model.Claim{ClaimNo: "C2024000001", PolicyID: pol.ID, CustomerID: cust.ID, Amount: 100000, Reason: "意外"})
	_, err := svc.UpdateClaimStatus(claim.ID, model.ClaimStatusApproved, "", "")
	if err == nil {
		t.Error("submitted->approved should fail")
	}
	_, err = svc.UpdateClaimStatus(claim.ID, model.ClaimStatusReviewing, "", "")
	if err != nil {
		t.Fatalf("submitted->reviewing: %v", err)
	}
	_, err = svc.UpdateClaimStatus(claim.ID, model.ClaimStatusSettled, "", "")
	if err == nil {
		t.Error("reviewing->settled should fail")
	}
	_, err = svc.UpdateClaimStatus(claim.ID, model.ClaimStatusApproved, "同意", "admin")
	if err != nil {
		t.Fatalf("reviewing->approved: %v", err)
	}
	_, err = svc.UpdateClaimStatus(claim.ID, model.ClaimStatusSettled, "", "")
	if err != nil {
		t.Fatalf("approved->settled: %v", err)
	}
	_, err = svc.UpdateClaimStatus(claim.ID, model.ClaimStatusRejected, "", "")
	if err == nil {
		t.Error("settled->rejected should fail")
	}
}

func TestCommissionCalculation(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 200000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 200000})
	com, err := svc.GenerateCommissionForPolicy(pol.ID)
	if err != nil {
		t.Fatalf("generate commission: %v", err)
	}
	expected := pol.Premium * int64(agent.CommissionRate) / 1000
	if com.Amount != expected {
		t.Errorf("commission amount = %d, want %d", com.Amount, expected)
	}
	if com.Status != model.CommissionStatusPending {
		t.Errorf("commission status = %s, want pending", com.Status)
	}
	_, err = svc.SettleCommission(com.ID)
	if err != nil {
		t.Fatalf("settle commission: %v", err)
	}
	com2, _ := svc.GetCommission(com.ID)
	if com2.Status != model.CommissionStatusSettled {
		t.Errorf("after settle status = %s, want settled", com2.Status)
	}
	_, err = svc.SettleCommission(com.ID)
	if err == nil {
		t.Error("settle again should fail")
	}
}

func TestListPagination(t *testing.T) {
	svc := newTestService()
	for i := 0; i < 5; i++ {
		_, _ = svc.CreateProduct(model.Product{Name: "产品", Code: "L00" + string(rune('1'+i)), Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	}
	items, total, err := svc.ListProducts(model.ProductFilter{}, 1, 2)
	if err != nil {
		t.Fatalf("list page 1: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("page items = %d, want 2", len(items))
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	items2, _, _ := svc.ListProducts(model.ProductFilter{}, 3, 2)
	if len(items2) != 1 {
		t.Errorf("page 3 items = %d, want 1", len(items2))
	}
}

func TestProductFilterMatch(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	_, _ = svc.CreateProduct(model.Product{Name: "健康险B", Code: "H001", Category: model.ProductCategoryHealth, Premium: 200000, Coverage: 1000000, Period: 20, Status: model.ProductStatusOffSale})
	items, total, _ := svc.ListProducts(model.ProductFilter{Category: model.ProductCategoryHealth}, 1, 10)
	if total != 1 || items[0].Name != "健康险B" {
		t.Errorf("filter by category failed")
	}
	items2, total2, _ := svc.ListProducts(model.ProductFilter{Status: model.ProductStatusOnSale}, 1, 10)
	if total2 != 1 || items2[0].Name != "寿险A" {
		t.Errorf("filter by status failed")
	}
	items3, total3, _ := svc.ListProducts(model.ProductFilter{Keyword: "健康"}, 1, 10)
	if total3 != 1 || items3[0].Name != "健康险B" {
		t.Errorf("filter by keyword failed")
	}
}

func TestCustomerFilterMatch(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	_, _ = svc.CreateCustomer(model.Customer{Name: "李四", IDCard: "110101199001011235", Phone: "13800138001", Gender: model.CustomerGenderFemale, BirthDate: "1990-01-02", Address: "上海"})
	items, total, _ := svc.ListCustomers(model.CustomerFilter{Gender: model.CustomerGenderFemale}, 1, 10)
	if total != 1 || items[0].Name != "李四" {
		t.Errorf("filter by gender failed")
	}
	items2, total2, _ := svc.ListCustomers(model.CustomerFilter{Keyword: "13800138000"}, 1, 10)
	if total2 != 1 || items2[0].Name != "张三" {
		t.Errorf("filter by phone keyword failed")
	}
}

func TestPolicyFilterMatch(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	items, total, _ := svc.ListPolicies(model.PolicyFilter{Status: model.PolicyStatusPending}, 1, 10)
	if total != 1 || items[0].ID != pol.ID {
		t.Errorf("filter by status failed")
	}
}

func TestUpdateProduct(t *testing.T) {
	svc := newTestService()
	p, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	up, err := svc.UpdateProduct(p.ID, model.Product{Name: "寿险A-改", Code: "L001", Category: model.ProductCategoryLife, Premium: 150000, Coverage: 600000, Period: 15, Status: model.ProductStatusOnSale})
	if err != nil {
		t.Fatalf("update product: %v", err)
	}
	if up.Name != "寿险A-改" || up.Premium != 150000 {
		t.Errorf("update failed: name=%s premium=%d", up.Name, up.Premium)
	}
	_, err = svc.UpdateProduct("notexist", model.Product{Name: "x", Code: "x", Category: model.ProductCategoryLife, Premium: 1, Coverage: 1, Period: 1, Status: model.ProductStatusOnSale})
	if err == nil {
		t.Error("update notexist should fail")
	}
}

func TestDeleteWithNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteProduct("notexist"); err == nil {
		t.Error("delete notexist product should fail")
	}
	if err := svc.DeleteCustomer("notexist"); err == nil {
		t.Error("delete notexist customer should fail")
	}
	if err := svc.DeleteAgent("notexist"); err == nil {
		t.Error("delete notexist agent should fail")
	}
	if err := svc.DeletePolicy("notexist"); err == nil {
		t.Error("delete notexist policy should fail")
	}
}

func TestPaymentFailedNoActivate(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	_, _ = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusFailed})
	p2, _ := svc.GetPolicy(pol.ID)
	if p2.Status != model.PolicyStatusPending {
		t.Errorf("failed payment should not activate, status=%s", p2.Status)
	}
}

func TestClaimCustomerMismatch(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	cust2, _ := svc.CreateCustomer(model.Customer{Name: "李四", IDCard: "110101199001011235", Phone: "13800138001", Gender: model.CustomerGenderFemale, BirthDate: "1990-01-02", Address: "上海"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	_, _ = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	_, err := svc.CreateClaim(model.Claim{ClaimNo: "C2024000001", PolicyID: pol.ID, CustomerID: cust2.ID, Amount: 10000, Reason: "意外"})
	if err == nil {
		t.Error("claim by mismatched customer should fail")
	}
}

func TestCommissionAmountZero(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 0})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	com, err := svc.GenerateCommissionForPolicy(pol.ID)
	if err != nil {
		t.Fatalf("generate commission: %v", err)
	}
	if com.Amount != 0 {
		t.Errorf("commission with 0 rate = %d, want 0", com.Amount)
	}
}

func TestStatsOverview(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	_, _ = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	_, _ = svc.CreateClaim(model.Claim{ClaimNo: "C2024000001", PolicyID: pol.ID, CustomerID: cust.ID, Amount: 50000, Reason: "意外"})
	_, _ = svc.GenerateCommissionForPolicy(pol.ID)
	policies, _, _ := svc.ListPolicies(model.PolicyFilter{}, 1, 1000)
	claims, _, _ := svc.ListClaims(model.ClaimFilter{}, 1, 1000)
	commissions, _, _ := svc.ListCommissions(model.CommissionFilter{}, 1, 1000)
	if len(policies) != 1 {
		t.Errorf("policy count = %d, want 1", len(policies))
	}
	if len(claims) != 1 {
		t.Errorf("claim count = %d, want 1", len(claims))
	}
	if len(commissions) != 1 {
		t.Errorf("commission count = %d, want 1", len(commissions))
	}
}

func TestPolicyDateValidation(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	_, err := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024/01/01", EndDate: "2025-01-01", Premium: 100000})
	if err == nil {
		t.Error("invalid start_date format should fail")
	}
	_, err = svc.CreatePolicy(model.Policy{PolicyNo: "P2024000002", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025/01/01", Premium: 100000})
	if err == nil {
		t.Error("invalid end_date format should fail")
	}
}

func TestClaimNoFormatValidation(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	_, _ = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	_, err := svc.CreateClaim(model.Claim{ClaimNo: "X2024000001", PolicyID: pol.ID, CustomerID: cust.ID, Amount: 10000, Reason: "意外"})
	if err == nil {
		t.Error("invalid claim_no format should fail")
	}
}

func TestPolicyNoFormatValidation(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	_, err := svc.CreatePolicy(model.Policy{PolicyNo: "2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	if err == nil {
		t.Error("invalid policy_no format should fail")
	}
}

func TestEmptyUpdatePayment(t *testing.T) {
	svc := newTestService()
	_, err := svc.UpdatePayment("notexist", model.Payment{Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	if err == nil {
		t.Error("update notexist payment should fail")
	}
}

func TestProductCategoryValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: "invalid", Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	if err == nil {
		t.Error("invalid category should fail")
	}
}

func TestAgentPhoneValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "12345678901", CommissionRate: 50})
	if err == nil {
		t.Error("invalid phone prefix should fail")
	}
}

func TestCustomerBirthDateValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-13-01", Address: "北京"})
	if err == nil {
		t.Error("invalid birth_date should fail")
	}
}

func TestMultiplePaymentsAccumulate(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	for i := 0; i < 10; i++ {
		_, _ = svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 10000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	}
	p2, _ := svc.GetPolicy(pol.ID)
	if p2.Status != model.PolicyStatusActive {
		t.Errorf("multiple small payments should activate, status=%s", p2.Status)
	}
}

func TestRefundPaymentNoReactivate(t *testing.T) {
	svc := newTestService()
	prod, _ := svc.CreateProduct(model.Product{Name: "寿险A", Code: "L001", Category: model.ProductCategoryLife, Premium: 100000, Coverage: 500000, Period: 10, Status: model.ProductStatusOnSale})
	cust, _ := svc.CreateCustomer(model.Customer{Name: "张三", IDCard: "110101199001011234", Phone: "13800138000", Gender: model.CustomerGenderMale, BirthDate: "1990-01-01", Address: "北京"})
	agent, _ := svc.CreateAgent(model.Agent{Name: "王代理", Code: "A001", Phone: "13900139000", CommissionRate: 50})
	pol, _ := svc.CreatePolicy(model.Policy{PolicyNo: "P2024000001", ProductID: prod.ID, CustomerID: cust.ID, AgentID: agent.ID, Beneficiary: "张三", StartDate: "2024-01-01", EndDate: "2025-01-01", Premium: 100000})
	pay, _ := svc.CreatePayment(model.Payment{PolicyID: pol.ID, Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusSuccess})
	p2, _ := svc.GetPolicy(pol.ID)
	if p2.Status != model.PolicyStatusActive {
		t.Fatalf("initial active status=%s", p2.Status)
	}
	_, _ = svc.UpdatePayment(pay.ID, model.Payment{Amount: 100000, PayDate: "2024-01-15", Method: model.PaymentMethodBank, Status: model.PaymentStatusRefunded})
	p3, _ := svc.GetPolicy(pol.ID)
	if p3.Status != model.PolicyStatusActive {
		t.Errorf("refund should not revert status, got=%s", p3.Status)
	}
}
