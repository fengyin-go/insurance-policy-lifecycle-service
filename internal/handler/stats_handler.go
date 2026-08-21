package handler

import (
	"net/http"
	"sort"
	"time"

	"insurance/internal/model"
	"insurance/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.getOverview)
	mux.HandleFunc("GET /api/stats/by-category", s.getStatsByCategory)
	mux.HandleFunc("GET /api/stats/by-agent", s.getStatsByAgent)
	mux.HandleFunc("GET /api/stats/by-policy-status", s.getStatsByPolicyStatus)
	mux.HandleFunc("GET /api/stats/customer-rank", s.getCustomerRank)
	mux.HandleFunc("GET /api/stats/export", s.exportStats)
}

func (s *Server) getOverview(w http.ResponseWriter, r *http.Request) {
	policies, _, _ := s.svc.ListPolicies(model.PolicyFilter{}, 1, 100000)
	claims, _, _ := s.svc.ListClaims(model.ClaimFilter{}, 1, 100000)
	commissions, _, _ := s.svc.ListCommissions(model.CommissionFilter{}, 1, 100000)
	var totalPremium, totalClaim, totalCommission int64
	for _, p := range policies {
		totalPremium += p.Premium
	}
	for _, c := range claims {
		if c.Status == model.ClaimStatusSettled {
			totalClaim += c.Amount
		}
	}
	for _, c := range commissions {
		totalCommission += c.Amount
	}
	httpx.OK(w, map[string]interface{}{
		"policy_count":     len(policies),
		"total_premium":    totalPremium,
		"claim_count":      len(claims),
		"total_claim":      totalClaim,
		"commission_count": len(commissions),
		"total_commission": totalCommission,
	})
}

func (s *Server) getStatsByCategory(w http.ResponseWriter, r *http.Request) {
	products, _, _ := s.svc.ListProducts(model.ProductFilter{}, 1, 100000)
	policies, _, _ := s.svc.ListPolicies(model.PolicyFilter{}, 1, 100000)
	claims, _, _ := s.svc.ListClaims(model.ClaimFilter{}, 1, 100000)
	catMap := make(map[string]map[string]interface{})
	for _, p := range products {
		catMap[p.ID] = map[string]interface{}{
			"category":      p.Category,
			"premium_total": int64(0),
			"claim_total":   int64(0),
			"policy_count":  0,
		}
	}
	for _, pol := range policies {
		if m, ok := catMap[pol.ProductID]; ok {
			m["premium_total"] = m["premium_total"].(int64) + pol.Premium
			m["policy_count"] = m["policy_count"].(int) + 1
		}
	}
	for _, c := range claims {
		if c.Status != model.ClaimStatusSettled {
			continue
		}
		pol, err := s.svc.GetPolicy(c.PolicyID)
		if err != nil {
			continue
		}
		if m, ok := catMap[pol.ProductID]; ok {
			m["claim_total"] = m["claim_total"].(int64) + c.Amount
		}
	}
	result := make([]map[string]interface{}, 0, len(catMap))
	for _, m := range catMap {
		result = append(result, m)
	}
	httpx.OK(w, result)
}

func (s *Server) getStatsByAgent(w http.ResponseWriter, r *http.Request) {
	agents, _, _ := s.svc.ListAgents(model.AgentFilter{}, 1, 100000)
	policies, _, _ := s.svc.ListPolicies(model.PolicyFilter{}, 1, 100000)
	commissions, _, _ := s.svc.ListCommissions(model.CommissionFilter{}, 1, 100000)
	agentMap := make(map[string]map[string]interface{})
	for _, a := range agents {
		agentMap[a.ID] = map[string]interface{}{
			"agent_id":         a.ID,
			"agent_name":       a.Name,
			"premium_total":    int64(0),
			"commission_total": int64(0),
			"policy_count":     0,
		}
	}
	for _, p := range policies {
		if m, ok := agentMap[p.AgentID]; ok {
			m["premium_total"] = m["premium_total"].(int64) + p.Premium
			m["policy_count"] = m["policy_count"].(int) + 1
		}
	}
	for _, c := range commissions {
		if m, ok := agentMap[c.AgentID]; ok {
			m["commission_total"] = m["commission_total"].(int64) + c.Amount
		}
	}
	result := make([]map[string]interface{}, 0, len(agentMap))
	for _, m := range agentMap {
		result = append(result, m)
	}
	httpx.OK(w, result)
}

func (s *Server) getStatsByPolicyStatus(w http.ResponseWriter, r *http.Request) {
	policies, _, _ := s.svc.ListPolicies(model.PolicyFilter{}, 1, 100000)
	statusMap := make(map[string]map[string]interface{})
	for _, p := range policies {
		m, ok := statusMap[p.Status]
		if !ok {
			m = map[string]interface{}{"status": p.Status, "count": 0, "premium_total": int64(0)}
			statusMap[p.Status] = m
		}
		m["count"] = m["count"].(int) + 1
		m["premium_total"] = m["premium_total"].(int64) + p.Premium
	}
	result := make([]map[string]interface{}, 0, len(statusMap))
	for _, m := range statusMap {
		result = append(result, m)
	}
	httpx.OK(w, result)
}

type customerRankItem struct {
	CustomerID   string `json:"customer_id"`
	CustomerName string `json:"customer_name"`
	PolicyCount  int    `json:"policy_count"`
	TotalPremium int64  `json:"total_premium"`
}

func (s *Server) getCustomerRank(w http.ResponseWriter, r *http.Request) {
	customers, _, _ := s.svc.ListCustomers(model.CustomerFilter{}, 1, 100000)
	policies, _, _ := s.svc.ListPolicies(model.PolicyFilter{}, 1, 100000)
	custMap := make(map[string]*customerRankItem)
	for _, c := range customers {
		custMap[c.ID] = &customerRankItem{
			CustomerID:   c.ID,
			CustomerName: c.Name,
			PolicyCount:  0,
			TotalPremium: 0,
		}
	}
	for _, p := range policies {
		if item, ok := custMap[p.CustomerID]; ok {
			item.PolicyCount++
			item.TotalPremium += p.Premium
		}
	}
	list := make([]*customerRankItem, 0, len(custMap))
	for _, item := range custMap {
		list = append(list, item)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].PolicyCount != list[j].PolicyCount {
			return list[i].PolicyCount > list[j].PolicyCount
		}
		return list[i].TotalPremium > list[j].TotalPremium
	})
	httpx.OK(w, list)
}

func (s *Server) exportStats(w http.ResponseWriter, r *http.Request) {
	policies, _, _ := s.svc.ListPolicies(model.PolicyFilter{}, 1, 100000)
	claims, _, _ := s.svc.ListClaims(model.ClaimFilter{}, 1, 100000)
	commissions, _, _ := s.svc.ListCommissions(model.CommissionFilter{}, 1, 100000)
	var totalPremium, totalClaim, totalCommission int64
	for _, p := range policies {
		totalPremium += p.Premium
	}
	for _, c := range claims {
		if c.Status == model.ClaimStatusSettled {
			totalClaim += c.Amount
		}
	}
	for _, c := range commissions {
		totalCommission += c.Amount
	}
	result := map[string]interface{}{
		"exported_at":      time.Now().Format("2006-01-02T15:04:05"),
		"policy_count":     len(policies),
		"total_premium":    totalPremium,
		"claim_count":      len(claims),
		"total_claim":      totalClaim,
		"commission_count": len(commissions),
		"total_commission": totalCommission,
	}
	httpx.OK(w, result)
}
