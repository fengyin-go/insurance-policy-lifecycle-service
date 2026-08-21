package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"insurance/internal/config"
	"insurance/internal/service"
	"insurance/internal/store"
	"insurance/pkg/httpx"
	"insurance/pkg/logger"
)

func newTestHandler() http.Handler {
	cfg := &config.Config{MaxPageSize: 100, AuthToken: "test-token"}
	log := logger.NewLevel(logger.LevelError)
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	server := NewServer(svc, log, cfg)
	return server.Routes()
}

func authReq(method, path string, body []byte) *http.Request {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", "application/json")
	return req
}

func parseBody(t *testing.T, rec *httptest.ResponseRecorder, out interface{}) {
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		t.Fatalf("parse body: %v, body=%s", err, rec.Body.String())
	}
}

func TestAuthMiddleware(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest("GET", "/api/products", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("no auth = %d, want 401", rec.Code)
	}

	req2 := authReq("GET", "/api/products", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Errorf("with auth = %d, want 200", rec2.Code)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	h := newTestHandler()
	okCount := 0
	for i := 0; i < 300; i++ {
		req := authReq("GET", "/api/products", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code == http.StatusOK {
			okCount++
		}
	}
	if okCount < 50 {
		t.Errorf("okCount = %d, expected >= 50", okCount)
	}
}

func TestProductHandlerCRUD(t *testing.T) {
	h := newTestHandler()

	body, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L001", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create product = %d, body=%s", rec.Code, rec.Body.String())
	}
	var createResp httpx.Response
	parseBody(t, rec, &createResp)
	pid, _ := createResp.Data.(map[string]interface{})["id"].(string)
	if pid == "" {
		t.Fatal("product id empty")
	}

	req2 := authReq("GET", "/api/products", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("list products = %d", rec2.Code)
	}

	req3 := authReq("GET", "/api/products/"+pid, nil)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("get product = %d", rec3.Code)
	}

	upBody, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A-改", "code": "L001", "category": "life",
		"premium": 150000, "coverage": 600000, "period": 15, "status": "on_sale",
	})
	req4 := authReq("PUT", "/api/products/"+pid, upBody)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusOK {
		t.Fatalf("update product = %d, body=%s", rec4.Code, rec4.Body.String())
	}

	req5 := authReq("DELETE", "/api/products/"+pid, nil)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusNoContent {
		t.Fatalf("delete product = %d", rec5.Code)
	}

	req6 := authReq("GET", "/api/products/"+pid, nil)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusNotFound {
		t.Errorf("get deleted = %d, want 404", rec6.Code)
	}
}

func TestProductDuplicateCode(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L001", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create product = %d", rec.Code)
	}
	req2 := authReq("POST", "/api/products", body)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusConflict {
		t.Errorf("duplicate = %d, want 409", rec2.Code)
	}
}

func TestCustomerHandlerCRUD(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011234", "phone": "13800138000",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req := authReq("POST", "/api/customers", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create customer = %d, body=%s", rec.Code, rec.Body.String())
	}
	var createResp httpx.Response
	parseBody(t, rec, &createResp)
	cid, _ := createResp.Data.(map[string]interface{})["id"].(string)

	req2 := authReq("GET", "/api/customers/"+cid, nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("get customer = %d", rec2.Code)
	}

	upBody, _ := json.Marshal(map[string]interface{}{
		"name": "张三-改", "id_card": "110101199001011234", "phone": "13800138000",
		"gender": "male", "birth_date": "1990-01-01", "address": "上海",
	})
	req3 := authReq("PUT", "/api/customers/"+cid, upBody)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("update customer = %d", rec3.Code)
	}

	req4 := authReq("DELETE", "/api/customers/"+cid, nil)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusNoContent {
		t.Fatalf("delete customer = %d", rec4.Code)
	}
}

func TestCustomerValidation(t *testing.T) {
	h := newTestHandler()
	cases := []map[string]interface{}{
		{"name": "", "id_card": "110101199001011234", "phone": "13800138000", "gender": "male", "birth_date": "1990-01-01", "address": "北京"},
		{"name": "张三", "id_card": "11010119900101", "phone": "13800138000", "gender": "male", "birth_date": "1990-01-01", "address": "北京"},
		{"name": "张三", "id_card": "110101199001011234", "phone": "13800", "gender": "male", "birth_date": "1990-01-01", "address": "北京"},
		{"name": "张三", "id_card": "110101199001011234", "phone": "13800138000", "gender": "unknown", "birth_date": "1990-01-01", "address": "北京"},
		{"name": "张三", "id_card": "110101199001011234", "phone": "13800138000", "gender": "male", "birth_date": "1990-13-01", "address": "北京"},
	}
	for i, c := range cases {
		body, _ := json.Marshal(c)
		req := authReq("POST", "/api/customers", body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("case %d = %d, want 400", i, rec.Code)
		}
	}
}

func TestAgentHandlerCRUD(t *testing.T) {
	h := newTestHandler()
	body, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A001", "phone": "13900139000",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req := authReq("POST", "/api/agents", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create agent = %d, body=%s", rec.Code, rec.Body.String())
	}
	var createResp httpx.Response
	parseBody(t, rec, &createResp)
	aid, _ := createResp.Data.(map[string]interface{})["id"].(string)

	req2 := authReq("GET", "/api/agents/"+aid, nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("get agent = %d", rec2.Code)
	}

	upBody, _ := json.Marshal(map[string]interface{}{
		"name": "王代理-改", "code": "A001", "phone": "13900139000",
		"commission_rate": 60, "level": "senior", "status": "active",
	})
	req3 := authReq("PUT", "/api/agents/"+aid, upBody)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("update agent = %d", rec3.Code)
	}

	req4 := authReq("DELETE", "/api/agents/"+aid, nil)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusNoContent {
		t.Fatalf("delete agent = %d", rec4.Code)
	}
}

func TestPolicyHandlerFlow(t *testing.T) {
	h := newTestHandler()

	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L001", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011234", "phone": "13800138000",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A001", "phone": "13900139000",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000001", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusCreated {
		t.Fatalf("create policy = %d, body=%s", rec4.Code, rec4.Body.String())
	}
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)
	polstatus, _ := polresp.Data.(map[string]interface{})["status"].(string)
	if polstatus != "pending" {
		t.Errorf("new policy status = %s, want pending", polstatus)
	}

	payb, _ := json.Marshal(map[string]interface{}{
		"policy_id": polid, "amount": 100000, "pay_date": "2024-01-15",
		"method": "bank", "status": "success",
	})
	req5 := authReq("POST", "/api/payments", payb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusCreated {
		t.Fatalf("create payment = %d, body=%s", rec5.Code, rec5.Body.String())
	}

	req6 := authReq("GET", "/api/policies/"+polid, nil)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	var polget httpx.Response
	parseBody(t, rec6, &polget)
	polstatus2, _ := polget.Data.(map[string]interface{})["status"].(string)
	if polstatus2 != "active" {
		t.Errorf("after payment status = %s, want active", polstatus2)
	}

	clb, _ := json.Marshal(map[string]interface{}{
		"claim_no": "C2024000001", "policy_id": polid, "customer_id": cid,
		"amount": 50000, "reason": "意外",
	})
	req7 := authReq("POST", "/api/claims", clb)
	rec7 := httptest.NewRecorder()
	h.ServeHTTP(rec7, req7)
	if rec7.Code != http.StatusCreated {
		t.Fatalf("create claim = %d, body=%s", rec7.Code, rec7.Body.String())
	}
	var clresp httpx.Response
	parseBody(t, rec7, &clresp)
	clid, _ := clresp.Data.(map[string]interface{})["id"].(string)

	clup, _ := json.Marshal(map[string]interface{}{"status": "reviewing"})
	req8 := authReq("PATCH", "/api/claims/"+clid+"/status", clup)
	rec8 := httptest.NewRecorder()
	h.ServeHTTP(rec8, req8)
	if rec8.Code != http.StatusOK {
		t.Fatalf("claim reviewing = %d", rec8.Code)
	}
	clup2, _ := json.Marshal(map[string]interface{}{"status": "approved", "review_remark": "同意", "reviewer_id": "admin"})
	req9 := authReq("PATCH", "/api/claims/"+clid+"/status", clup2)
	rec9 := httptest.NewRecorder()
	h.ServeHTTP(rec9, req9)
	if rec9.Code != http.StatusOK {
		t.Fatalf("claim approved = %d", rec9.Code)
	}

	req10 := authReq("GET", "/api/commissions", nil)
	rec10 := httptest.NewRecorder()
	h.ServeHTTP(rec10, req10)
	if rec10.Code != http.StatusOK {
		t.Fatalf("list commissions = %d", rec10.Code)
	}
}

func TestPolicyStatusMachineHandler(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L002", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011235", "phone": "13800138001",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A002", "phone": "13900139001",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000002", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	stb, _ := json.Marshal(map[string]interface{}{"status": "lapsed"})
	req5 := authReq("PATCH", "/api/policies/"+polid+"/status", stb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusBadRequest {
		t.Errorf("pending->lapsed = %d, want 400", rec5.Code)
	}

	stb2, _ := json.Marshal(map[string]interface{}{"status": "surrendered"})
	req6 := authReq("PATCH", "/api/policies/"+polid+"/status", stb2)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusOK {
		t.Fatalf("pending->surrendered = %d", rec6.Code)
	}

	stb3, _ := json.Marshal(map[string]interface{}{"status": "active"})
	req7 := authReq("PATCH", "/api/policies/"+polid+"/status", stb3)
	rec7 := httptest.NewRecorder()
	h.ServeHTTP(rec7, req7)
	if rec7.Code != http.StatusBadRequest {
		t.Errorf("surrendered->active = %d, want 400", rec7.Code)
	}
}

func TestClaimOverCoverage(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L003", "category": "life",
		"premium": 100000, "coverage": 50000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011236", "phone": "13800138002",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A003", "phone": "13900139002",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000003", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	payb, _ := json.Marshal(map[string]interface{}{
		"policy_id": polid, "amount": 100000, "pay_date": "2024-01-15",
		"method": "bank", "status": "success",
	})
	req5 := authReq("POST", "/api/payments", payb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)

	clb, _ := json.Marshal(map[string]interface{}{
		"claim_no": "C2024000002", "policy_id": polid, "customer_id": cid,
		"amount": 60000, "reason": "意外",
	})
	req6 := authReq("POST", "/api/claims", clb)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusBadRequest {
		t.Errorf("claim over coverage = %d, want 400", rec6.Code)
	}
}

func TestStatsEndpoints(t *testing.T) {
	h := newTestHandler()
	endpoints := []string{
		"/api/stats/overview",
		"/api/stats/by-category",
		"/api/stats/by-agent",
		"/api/stats/by-policy-status",
		"/api/stats/customer-rank",
		"/api/stats/export",
	}
	for _, ep := range endpoints {
		req := authReq("GET", ep, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("%s = %d, want 200", ep, rec.Code)
		}
	}
}

func TestPolicyFilterByStatus(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L004", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011237", "phone": "13800138003",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A004", "phone": "13900139003",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000004", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)

	req5 := authReq("GET", "/api/policies?status=pending", nil)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusOK {
		t.Fatalf("list pending = %d", rec5.Code)
	}
	var listResp httpx.Response
	parseBody(t, rec5, &listResp)
	items := listResp.Data.(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("pending policies = %d, want 1", len(items))
	}
}

func TestProductFilterByCategory(t *testing.T) {
	h := newTestHandler()
	for i, cat := range []string{"life", "health", "accident"} {
		pb, _ := json.Marshal(map[string]interface{}{
			"name": "产品", "code": "CODE" + string(rune('0'+i)),
			"category": cat, "premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
		})
		req := authReq("POST", "/api/products", pb)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create product %s = %d", cat, rec.Code)
		}
	}
	req := authReq("GET", "/api/products?category=health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var listResp httpx.Response
	parseBody(t, rec, &listResp)
	items := listResp.Data.(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("health products = %d, want 1", len(items))
	}
}

func TestPaymentListFilter(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L005", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011238", "phone": "13800138004",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A005", "phone": "13900139004",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000005", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	payb, _ := json.Marshal(map[string]interface{}{
		"policy_id": polid, "amount": 100000, "pay_date": "2024-01-15",
		"method": "bank", "status": "success",
	})
	req5 := authReq("POST", "/api/payments", payb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)

	req6 := authReq("GET", "/api/payments?method=bank", nil)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	var listResp httpx.Response
	parseBody(t, rec6, &listResp)
	items := listResp.Data.(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("bank payments = %d, want 1", len(items))
	}
}

func TestClaimStatusInvalidTransition(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L006", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011239", "phone": "13800138005",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A006", "phone": "13900139005",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000006", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	payb, _ := json.Marshal(map[string]interface{}{
		"policy_id": polid, "amount": 100000, "pay_date": "2024-01-15",
		"method": "bank", "status": "success",
	})
	req5 := authReq("POST", "/api/payments", payb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)

	clb, _ := json.Marshal(map[string]interface{}{
		"claim_no": "C2024000003", "policy_id": polid, "customer_id": cid,
		"amount": 10000, "reason": "意外",
	})
	req6 := authReq("POST", "/api/claims", clb)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	var clresp httpx.Response
	parseBody(t, rec6, &clresp)
	clid, _ := clresp.Data.(map[string]interface{})["id"].(string)

	stb, _ := json.Marshal(map[string]interface{}{"status": "settled"})
	req7 := authReq("PATCH", "/api/claims/"+clid+"/status", stb)
	rec7 := httptest.NewRecorder()
	h.ServeHTTP(rec7, req7)
	if rec7.Code != http.StatusBadRequest {
		t.Errorf("submitted->settled = %d, want 400", rec7.Code)
	}
}

func TestCommissionSettleAndCancel(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L007", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011240", "phone": "13800138006",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A007", "phone": "13900139006",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000007", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	comb, _ := json.Marshal(map[string]interface{}{
		"agent_id": aid, "policy_id": polid, "amount": 5000,
	})
	req5 := authReq("POST", "/api/commissions", comb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusCreated {
		t.Fatalf("create commission = %d", rec5.Code)
	}
	var comresp httpx.Response
	parseBody(t, rec5, &comresp)
	comid, _ := comresp.Data.(map[string]interface{})["id"].(string)

	req6 := authReq("POST", "/api/commissions/"+comid+"/settle", nil)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusOK {
		t.Fatalf("settle commission = %d", rec6.Code)
	}
	var comget httpx.Response
	parseBody(t, rec6, &comget)
	comstatus, _ := comget.Data.(map[string]interface{})["status"].(string)
	if comstatus != "settled" {
		t.Errorf("after settle status = %s, want settled", comstatus)
	}

	req7 := authReq("POST", "/api/commissions/"+comid+"/cancel", nil)
	rec7 := httptest.NewRecorder()
	h.ServeHTTP(rec7, req7)
	if rec7.Code != http.StatusBadRequest {
		t.Errorf("cancel settled = %d, want 400", rec7.Code)
	}
}

func TestNotFoundEndpoints(t *testing.T) {
	h := newTestHandler()
	cases := []struct {
		method string
		path   string
		body   string
	}{
		{"GET", "/api/products/notexist", ""},
		{"PUT", "/api/products/notexist", `{"name":"x","code":"x","category":"life","premium":1,"coverage":1,"period":1,"status":"on_sale"}`},
		{"DELETE", "/api/products/notexist", ""},
		{"GET", "/api/customers/notexist", ""},
		{"GET", "/api/agents/notexist", ""},
		{"GET", "/api/policies/notexist", ""},
		{"GET", "/api/payments/notexist", ""},
		{"GET", "/api/claims/notexist", ""},
		{"GET", "/api/commissions/notexist", ""},
	}
	for _, c := range cases {
		var req *http.Request
		if c.body != "" {
			req = authReq(c.method, c.path, []byte(c.body))
		} else {
			req = authReq(c.method, c.path, nil)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", c.method, c.path, rec.Code)
		}
	}
}

func TestBadRequestBody(t *testing.T) {
	h := newTestHandler()
	req := authReq("POST", "/api/products", []byte("not json"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad body = %d, want 400", rec.Code)
	}
}

func TestPaginationParams(t *testing.T) {
	h := newTestHandler()
	for i := 0; i < 25; i++ {
		pb, _ := json.Marshal(map[string]interface{}{
			"name": "产品", "code": "P" + string(rune('A'+i%26)) + string(rune('0'+i/26)),
			"category": "life", "premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
		})
		req := authReq("POST", "/api/products", pb)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create product %d = %d", i, rec.Code)
		}
	}
	req := authReq("GET", "/api/products?page=1&size=10", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var listResp httpx.Response
	parseBody(t, rec, &listResp)
	items := listResp.Data.(map[string]interface{})["items"].([]interface{})
	if len(items) != 10 {
		t.Errorf("page 1 size 10 = %d, want 10", len(items))
	}
	pagination := listResp.Data.(map[string]interface{})["pagination"].(map[string]interface{})
	total := int(pagination["total"].(float64))
	if total < 25 {
		t.Errorf("total = %d, want >= 25", total)
	}
}

func TestClaimOnPendingPolicy(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L008", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011241", "phone": "13800138007",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A008", "phone": "13900139007",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000008", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	clb, _ := json.Marshal(map[string]interface{}{
		"claim_no": "C2024000004", "policy_id": polid, "customer_id": cid,
		"amount": 10000, "reason": "意外",
	})
	req5 := authReq("POST", "/api/claims", clb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusBadRequest {
		t.Errorf("claim on pending = %d, want 400", rec5.Code)
	}
}

func TestPolicyNoFormatValidation(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L009", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011242", "phone": "13800138008",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A009", "phone": "13900139008",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "2024000009", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusBadRequest {
		t.Errorf("invalid policy_no = %d, want 400", rec4.Code)
	}
}

func TestClaimNoFormatValidation(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L010", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011243", "phone": "13800138009",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A010", "phone": "13900139009",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000010", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	payb, _ := json.Marshal(map[string]interface{}{
		"policy_id": polid, "amount": 100000, "pay_date": "2024-01-15",
		"method": "bank", "status": "success",
	})
	req5 := authReq("POST", "/api/payments", payb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)

	clb, _ := json.Marshal(map[string]interface{}{
		"claim_no": "X2024000010", "policy_id": polid, "customer_id": cid,
		"amount": 10000, "reason": "意外",
	})
	req6 := authReq("POST", "/api/claims", clb)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusBadRequest {
		t.Errorf("invalid claim_no = %d, want 400", rec6.Code)
	}
}

func TestUpdatePaymentStatus(t *testing.T) {
	h := newTestHandler()
	pb, _ := json.Marshal(map[string]interface{}{
		"name": "寿险A", "code": "L011", "category": "life",
		"premium": 100000, "coverage": 500000, "period": 10, "status": "on_sale",
	})
	req := authReq("POST", "/api/products", pb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var presp httpx.Response
	parseBody(t, rec, &presp)
	pid, _ := presp.Data.(map[string]interface{})["id"].(string)

	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011244", "phone": "13800138010",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req2 := authReq("POST", "/api/customers", cb)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var cresp httpx.Response
	parseBody(t, rec2, &cresp)
	cid, _ := cresp.Data.(map[string]interface{})["id"].(string)

	ab, _ := json.Marshal(map[string]interface{}{
		"name": "王代理", "code": "A011", "phone": "13900139010",
		"commission_rate": 50, "level": "senior", "status": "active",
	})
	req3 := authReq("POST", "/api/agents", ab)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	var aresp httpx.Response
	parseBody(t, rec3, &aresp)
	aid, _ := aresp.Data.(map[string]interface{})["id"].(string)

	polb, _ := json.Marshal(map[string]interface{}{
		"policy_no": "P2024000011", "product_id": pid, "customer_id": cid,
		"agent_id": aid, "beneficiary": "张三", "start_date": "2024-01-01",
		"end_date": "2025-01-01", "premium": 100000,
	})
	req4 := authReq("POST", "/api/policies", polb)
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	var polresp httpx.Response
	parseBody(t, rec4, &polresp)
	polid, _ := polresp.Data.(map[string]interface{})["id"].(string)

	payb, _ := json.Marshal(map[string]interface{}{
		"policy_id": polid, "amount": 100000, "pay_date": "2024-01-15",
		"method": "bank", "status": "pending",
	})
	req5 := authReq("POST", "/api/payments", payb)
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	var payresp httpx.Response
	parseBody(t, rec5, &payresp)
	payid, _ := payresp.Data.(map[string]interface{})["id"].(string)

	upb, _ := json.Marshal(map[string]interface{}{
		"amount": 100000, "pay_date": "2024-01-15",
		"method": "bank", "status": "success",
	})
	req6 := authReq("PUT", "/api/payments/"+payid, upb)
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusOK {
		t.Fatalf("update payment = %d", rec6.Code)
	}

	req7 := authReq("GET", "/api/policies/"+polid, nil)
	rec7 := httptest.NewRecorder()
	h.ServeHTTP(rec7, req7)
	var polget httpx.Response
	parseBody(t, rec7, &polget)
	polstatus, _ := polget.Data.(map[string]interface{})["status"].(string)
	if polstatus != "active" {
		t.Errorf("after payment update status = %s, want active", polstatus)
	}
}

func TestAgentFilterByLevel(t *testing.T) {
	h := newTestHandler()
	for i, level := range []string{"junior", "senior", "expert"} {
		ab, _ := json.Marshal(map[string]interface{}{
			"name": "代理" + level, "code": "L" + strings.ToUpper(level), "phone": "1390013901" + string(rune('0'+i)),
			"commission_rate": 50, "level": level, "status": "active",
		})
		req := authReq("POST", "/api/agents", ab)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create agent %s = %d", level, rec.Code)
		}
	}
	req := authReq("GET", "/api/agents?level=senior", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var listResp httpx.Response
	parseBody(t, rec, &listResp)
	items := listResp.Data.(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("senior agents = %d, want 1", len(items))
	}
}

func TestCustomerFilterByPhone(t *testing.T) {
	h := newTestHandler()
	cb, _ := json.Marshal(map[string]interface{}{
		"name": "张三", "id_card": "110101199001011245", "phone": "13800138011",
		"gender": "male", "birth_date": "1990-01-01", "address": "北京",
	})
	req := authReq("POST", "/api/customers", cb)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	req2 := authReq("GET", "/api/customers?phone=13800138011", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	var listResp httpx.Response
	parseBody(t, rec2, &listResp)
	items := listResp.Data.(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("filter by phone = %d, want 1", len(items))
	}
}

func TestProductPremiumRangeFilter(t *testing.T) {
	h := newTestHandler()
	for _, prem := range []int64{50000, 100000, 200000} {
		pb, _ := json.Marshal(map[string]interface{}{
			"name": "产品", "code": "R" + string(rune('0'+prem/50000)),
			"category": "life", "premium": prem, "coverage": prem * 5, "period": 10, "status": "on_sale",
		})
		req := authReq("POST", "/api/products", pb)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create product prem=%d = %d", prem, rec.Code)
		}
	}
	req := authReq("GET", "/api/products?min_premium=80000&max_premium=150000", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var listResp httpx.Response
	parseBody(t, rec, &listResp)
	items := listResp.Data.(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("premium range filter = %d, want 1", len(items))
	}
}
