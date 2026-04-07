package tests

import (
	svcResp "ASP/internal/service/DTO/response"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Create Tests

func TestAdminBrandCreate_Forbidden(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, false)
	body := `{"brand_name":"b","brand_description":"desc","client_id":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/brand/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestAdminBrandCreate_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/brand/create", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandCreate_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandCreateErr: errors.New("svc-fail"),
	}, true)
	body := `{"brand_name":"b","brand_description":"desc","client_id":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/brand/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 (mapped from svc error), got %d", w.Code)
	}
}

func TestAdminBrandCreate_Success(t *testing.T) {
	setupAdminTestConfig()
	detail := &svcResp.BrandDetail{
		ID:               1,
		BrandName:        "b",
		BrandDescription: "desc",
		ClientID:         1,
	}
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandCreateRes: detail,
	}, true)
	body := `{"brand_name":"b","brand_description":"desc","client_id":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/brand/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"brand_name":"b"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

// Update Tests

func TestAdminBrandUpdate_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	body := `{}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/brand/update/abc", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandUpdate_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/brand/update/1", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandUpdate_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandUpdateNameErr: errors.New("name-fail"),
	}, true)
	body := `{"brand_name":"newname"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/brand/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandUpdate_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	body := `{"brand_name":"n","brand_description":"d"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/brand/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

// Delete Tests

func TestAdminBrandDelete_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/brand/delete/abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandDelete_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandDeleteErr: errors.New("del-fail"),
	}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/brand/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandDelete_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/brand/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

// List Tests

func TestAdminBrandList_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/list?page=abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandList_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandListErr: errors.New("list-fail"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandList_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandListRes: []svcResp.BrandSummary{
			{ID: 1, BrandName: "b1"},
		},
		brandListTotal: 1,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

// Detail Tests

func TestAdminBrandDetail_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/detail/abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandDetail_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandDetailErr: errors.New("detail-fail"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandDetail_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandDetailRes: &svcResp.BrandDetail{
			ID:        1,
			BrandName: "b",
		},
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"brand_name":"b"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

// Search Tests

func TestAdminBrandSearch_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/search?page=abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandSearch_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandSearchErr: errors.New("search-fail"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/search?q=key&page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminBrandSearch_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithBrandHandler(&fakeClientService{
		brandSearchRes: []svcResp.BrandSummary{
			{ID: 1, BrandName: "b1"},
		},
		brandSearchTotal: 1,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/brand/search?q=key&page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}
