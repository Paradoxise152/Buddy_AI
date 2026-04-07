package tests

import (
	svcResp "ASP/internal/service/DTO/response"
	"ASP/internal/service/manage"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Client Benefit Tests

func TestAdminClientBenefitCreate_Forbidden(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, false)
	body := `{"benefit_name":"Gold","benefit_quota":100,"benefit_price":1000}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client-benefit/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestAdminClientBenefitCreate_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client-benefit/create", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientBenefitCreate_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitCreateErr: errors.New("svc-error"),
	}, true)
	body := `{"benefit_name":"Gold","benefit_quota":100,"benefit_price":1000}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client-benefit/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest { // default mapped error is 400
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientBenefitCreate_Success(t *testing.T) {
	setupAdminTestConfig()
	detail := &svcResp.ClientBenefitDetail{
		ID:                 1,
		BenefitName:        "Gold",
		BenefitDescription: "Gold Plan",
		BenefitQuota:       100,
		BenefitPrice:       1000,
	}
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitCreateRes: detail,
	}, true)
	body := `{"benefit_name":"Gold","benefit_description":"Gold Plan","benefit_quota":100,"benefit_price":1000}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client-benefit/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"benefit_name":"Gold"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminClientBenefitUpdate_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client-benefit/update/abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientBenefitUpdate_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client-benefit/update/1", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientBenefitUpdate_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	body := `{"benefit_name":"NewName","benefit_description":"New Desc","benefit_quota":200,"benefit_price":2000,"enabled":true}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminClientBenefitDelete_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/client-benefit/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminClientBenefitList_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitListRes: []svcResp.ClientBenefitSummary{
			{ID: 1, BenefitName: "Gold"},
		},
		clientBenefitListTotal: 1,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client-benefit/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminClientBenefitDetail_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitDetailRes: &svcResp.ClientBenefitDetail{
			ID:          1,
			BenefitName: "Gold",
		},
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client-benefit/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"benefit_name":"Gold"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminClientBenefitDetail_NotFound(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitDetailErr: manage.ErrClientBenefitNotFound,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client-benefit/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestAdminClientBenefitUpdate_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	// Test error on Name update
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitUpdateNameErr: errors.New("update-name-err"),
	}, true)
	body := `{"benefit_name":"FailName"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientBenefitDelete_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitDeleteErr: manage.ErrPermissionDenied,
	}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/client-benefit/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestAdminClientBenefitList_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		clientBenefitListErr: errors.New("list-err"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client-benefit/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// User Benefit Tests

func TestAdminUserBenefitCreate_Forbidden(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, false)
	body := `{"benefit_name":"Basic","benefit_description":"Desc","benefit_valid_days":30,"benefit_quota":10,"benefit_price":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/user-benefit/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestAdminUserBenefitCreate_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/user-benefit/create", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminUserBenefitCreate_Success(t *testing.T) {
	setupAdminTestConfig()
	detail := &svcResp.UserBenefitDetail{
		ID:                 1,
		BenefitName:        "Basic",
		BenefitDescription: "Basic Plan",
		BenefitValidDays:   30,
		BenefitQuota:       10,
		BenefitPrice:       100,
	}
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		userBenefitCreateRes: detail,
	}, true)
	body := `{"benefit_name":"Basic","benefit_description":"Basic Plan","benefit_valid_days":30,"benefit_quota":10,"benefit_price":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/user-benefit/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"benefit_name":"Basic"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminUserBenefitUpdate_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	body := `{"benefit_name":"BasicPlus","benefit_description":"Plus","benefit_valid_days":40,"benefit_quota":20,"benefit_price":200,"enabled":true}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/user-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminUserBenefitDelete_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/user-benefit/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminUserBenefitList_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		userBenefitListRes: []svcResp.UserBenefitSummary{
			{ID: 1, BenefitName: "Basic"},
		},
		userBenefitListTotal: 1,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/user-benefit/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminUserBenefitDetail_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		userBenefitDetailRes: &svcResp.UserBenefitDetail{
			ID:          1,
			BenefitName: "Basic",
		},
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/user-benefit/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"benefit_name":"Basic"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminUserBenefitDetail_NotFound(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		userBenefitDetailErr: manage.ErrUserBenefitNotFound,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/user-benefit/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestAdminUserBenefitUpdate_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	// Test error on Quota update
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		userBenefitUpdateQuotaErr: manage.ErrInvalidBenefitQuota,
	}, true)
	body := `{"benefit_quota":-1}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/user-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminUserBenefitDelete_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		userBenefitDeleteErr: errors.New("del-err"),
	}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/user-benefit/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminUserBenefitList_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBenefitHandler(&fakeBenefitService{
		userBenefitListErr: errors.New("list-err"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/user-benefit/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// Additional Coverage Tests

func TestAdminErrorMapping_Coverage(t *testing.T) {
	setupAdminTestConfig()
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{"InvalidID", manage.ErrInvalidID, http.StatusBadRequest, "invalid id"},
		{"EmptyName", manage.ErrEmptyBenefitName, http.StatusBadRequest, "benefit name cannot be empty"},
		{"InvalidPrice", manage.ErrInvalidBenefitPrice, http.StatusBadRequest, "invalid benefit price"},
		{"InvalidDays", manage.ErrInvalidBenefitValidDays, http.StatusBadRequest, "invalid benefit valid days"},
		{"InvalidPage", manage.ErrInvalidPageParam, http.StatusBadRequest, "invalid pagination parameters"},
		{"PermissionDenied", manage.ErrPermissionDenied, http.StatusForbidden, "permission denied"},
		{"InvalidQuota", manage.ErrInvalidBenefitQuota, http.StatusBadRequest, "invalid benefit quota"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We can use any endpoint that calls mapBenefitError, e.g. Create
			engine := newEngineWithBenefitHandler(&fakeBenefitService{
				clientBenefitCreateErr: tt.err,
			}, true)
			body := `{"benefit_name":"Gold","benefit_description":"Desc","benefit_quota":100,"benefit_price":1000}`
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client-benefit/create", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			engine.ServeHTTP(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("name %s: expected status %d, got %d", tt.name, tt.wantStatus, w.Code)
			}
			if !strings.Contains(w.Body.String(), tt.wantMsg) {
				t.Errorf("name %s: expected error msg containing %q, got %q", tt.name, tt.wantMsg, w.Body.String())
			}
		})
	}
}

func TestAdminClientBenefitUpdate_Partial(t *testing.T) {
	setupAdminTestConfig()
	// Test updating only Name
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	body := `{"benefit_name":"UpdatedName"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Test updating only Price
	engine = newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	body = `{"benefit_price":5000}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/client-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Test updating only Enabled (pointer check)
	engine = newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	body = `{"enabled":false}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/client-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminUserBenefitUpdate_Partial(t *testing.T) {
	setupAdminTestConfig()
	// Test updating only ValidDays
	engine := newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	body := `{"benefit_valid_days":90}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/user-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Test updating only Description
	engine = newEngineWithBenefitHandler(&fakeBenefitService{}, true)
	body = `{"benefit_description":"Updated Desc"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/user-benefit/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
