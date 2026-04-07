package manage_test

import (
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/config"
	"ASP/internal/global"
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
	managesvc "ASP/internal/service/manage"
	"ASP/pkg/jwt"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// --- Mocks ---

type fakeClientRepo struct {
	repo.ClientRepo // Embed interface to satisfy it, only override needed methods

	getByIDRes *manage.Client
	getByIDErr error

	updateNameErr     error
	updateEmailErr    error
	updatePasswordErr error
}

func (f *fakeClientRepo) GetByID(ctx context.Context, id uint) (*manage.Client, error) {
	return f.getByIDRes, f.getByIDErr
}
func (f *fakeClientRepo) UpdateName(ctx context.Context, id int64, name string) error {
	return f.updateNameErr
}
func (f *fakeClientRepo) UpdateEmail(ctx context.Context, id int64, email string) error {
	return f.updateEmailErr
}
func (f *fakeClientRepo) UpdatePassword(ctx context.Context, id int64, hashed string) error {
	return f.updatePasswordErr
}

// Satisfy other interface methods with panic or no-op if called (should not be called in these tests)
func (f *fakeClientRepo) Create(ctx context.Context, client *manage.Client) error { return nil }
func (f *fakeClientRepo) GetByClientID(ctx context.Context, clientID string) (*manage.Client, error) {
	return nil, nil
}
func (f *fakeClientRepo) GetByUsername(ctx context.Context, username string) (*manage.Client, error) {
	return nil, nil
}
func (f *fakeClientRepo) GetByEmail(ctx context.Context, email string) (*manage.Client, error) {
	return nil, nil
}
func (f *fakeClientRepo) List(ctx context.Context, page common.Page) ([]manage.Client, int64, error) {
	return nil, 0, nil
}
func (f *fakeClientRepo) SearchByUsername(ctx context.Context, keyword string, page common.Page) ([]manage.Client, int64, error) {
	return nil, 0, nil
}
func (f *fakeClientRepo) Enable(ctx context.Context, id int64) error     { return nil }
func (f *fakeClientRepo) Disable(ctx context.Context, id int64) error    { return nil }
func (f *fakeClientRepo) SoftDelete(ctx context.Context, id int64) error { return nil }
func (f *fakeClientRepo) UpdateBenefit(ctx context.Context, id int64, benefit *manage.ClientBenefit) error {
	return nil
}
func (f *fakeClientRepo) UpdateMembership(ctx context.Context, id int64, durationMonths int) error {
	return nil
}

type fakeBrandRepo struct {
	repo.BrandRepo
	countByClientIDRes int64
	countByClientIDErr error
	countDevicesRes    uint
	countDevicesErr    error
}

func (f *fakeBrandRepo) CountByClientID(ctx context.Context, clientID uint) (int64, error) {
	return f.countByClientIDRes, f.countByClientIDErr
}
func (f *fakeBrandRepo) CountDevicesByClientID(ctx context.Context, clientID uint) (uint, error) {
	return f.countDevicesRes, f.countDevicesErr
}

type fakeDeviceModelRepo struct {
	repo.DeviceModelRepo
	countByClientIDRes int64
	countByClientIDErr error
}

func (f *fakeDeviceModelRepo) CountByClientID(ctx context.Context, clientID uint) (int64, error) {
	return f.countByClientIDRes, f.countByClientIDErr
}

type fakeBenefitRepo struct {
	repo.BenefitRepo
	getClientBenefitRes *manage.ClientBenefit
	getClientBenefitErr error
}

func (f *fakeBenefitRepo) GetClientBenefitByID(ctx context.Context, id int64) (*manage.ClientBenefit, error) {
	return f.getClientBenefitRes, f.getClientBenefitErr
}

type fakeClientProfileService struct {
	updateProfileErr  error
	updatePasswordErr error
	getProfileRes     *response.ClientProfileResponse
	getProfileErr     error
}

func (f *fakeClientProfileService) UpdateProfile(ctx context.Context, clientID uint, req request.ClientUpdateProfileRequest) error {
	return f.updateProfileErr
}

func (f *fakeClientProfileService) UpdatePassword(ctx context.Context, clientID uint, req request.ClientUpdatePasswordRequest) error {
	return f.updatePasswordErr
}

func (f *fakeClientProfileService) GetProfile(ctx context.Context, clientID uint) (*response.ClientProfileResponse, error) {
	return f.getProfileRes, f.getProfileErr
}

// --- Helpers ---

func setupTestConfig() {
	global.Config = &config.Config{
		Server: config.ServerConfig{
			Mode: "test",
		},
		JWT: config.JWTConfig{
			Secret: "test-secret",
			Expire: 3600,
			Issuer: "asp-test",
		},
	}
	global.JWTBlocklist = jwt.NewTokenBlocklist()
}

func newEngineWithProfileHandler(srv managesvc.ClientProfileService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Mock middleware to set userID
	r.Use(func(c *gin.Context) {
		c.Set("userID", uint(1))
		c.Next()
	})

	h := v1.NewClientProfileHandler(srv)

	g := r.Group("/api/v1/manage/client")
	g.GET("/profile", h.GetProfile)
	g.PUT("/profile", h.UpdateProfile)
	g.PUT("/password", h.UpdatePassword)

	return r
}

// --- Service Tests ---

func TestService_UpdateProfile_Success(t *testing.T) {
	mockRepo := &fakeClientRepo{
		getByIDRes: &manage.Client{Model: manage.Client{}.Model}, // Found
	}
	svc := managesvc.NewClientProfileService(mockRepo, nil, nil, nil)

	req := request.ClientUpdateProfileRequest{
		Username: "newuser",
		Email:    "new@test.com",
	}

	err := svc.UpdateProfile(context.Background(), 1, req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestService_UpdateProfile_ClientNotFound(t *testing.T) {
	mockRepo := &fakeClientRepo{
		getByIDErr: errors.New("not found"),
	}
	svc := managesvc.NewClientProfileService(mockRepo, nil, nil, nil)

	req := request.ClientUpdateProfileRequest{Username: "u", Email: "e"}
	err := svc.UpdateProfile(context.Background(), 1, req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_UpdatePassword_Success(t *testing.T) {
	// Setup client with password "oldpass"
	client := &manage.Client{}
	client.SetPassword("oldpass")

	mockRepo := &fakeClientRepo{
		getByIDRes: client,
	}
	svc := managesvc.NewClientProfileService(mockRepo, nil, nil, nil)

	req := request.ClientUpdatePasswordRequest{
		OldPassword: "oldpass",
		NewPassword: "newpass",
	}

	err := svc.UpdatePassword(context.Background(), 1, req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify repo update called is implicitly checked if we had a mock controller,
	// here we assume success if no error returned from UpdatePassword (which returns nil in fakeRepo)
}

func TestService_UpdatePassword_WrongOldPassword(t *testing.T) {
	client := &manage.Client{}
	client.SetPassword("oldpass")

	mockRepo := &fakeClientRepo{
		getByIDRes: client,
	}
	svc := managesvc.NewClientProfileService(mockRepo, nil, nil, nil)

	req := request.ClientUpdatePasswordRequest{
		OldPassword: "wrongpass",
		NewPassword: "newpass",
	}

	err := svc.UpdatePassword(context.Background(), 1, req)
	if err == nil {
		t.Fatal("expected error for wrong password, got nil")
	}
	if err.Error() != "old password verification failed" {
		t.Fatalf("expected verification error, got %v", err)
	}
}

// --- Handler Tests ---

func TestHandler_UpdateProfile_Success(t *testing.T) {
	setupTestConfig()
	engine := newEngineWithProfileHandler(&fakeClientProfileService{})

	body := `{"username":"u","email":"e@x.com"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/manage/client/profile", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestHandler_UpdateProfile_BindError(t *testing.T) {
	setupTestConfig()
	engine := newEngineWithProfileHandler(&fakeClientProfileService{})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/manage/client/profile", strings.NewReader("bad"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandler_UpdateProfile_ServiceError(t *testing.T) {
	setupTestConfig()
	engine := newEngineWithProfileHandler(&fakeClientProfileService{
		updateProfileErr: errors.New("service error"),
	})

	body := `{"username":"u","email":"e@x.com"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/manage/client/profile", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestHandler_UpdateProfile_InvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", "string_id") // Invalid type
		c.Next()
	})
	h := v1.NewClientProfileHandler(&fakeClientProfileService{})
	r.PUT("/api/v1/manage/client/profile", h.UpdateProfile)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/manage/client/profile", strings.NewReader(`{"username":"u","email":"e@x.com"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestHandler_GetProfile_InvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", "string_id") // Invalid type
		c.Next()
	})
	h := v1.NewClientProfileHandler(&fakeClientProfileService{})
	r.GET("/api/v1/manage/client/profile", h.GetProfile)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/manage/client/profile", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestHandler_UpdateProfile_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// No middleware to set userID
	h := v1.NewClientProfileHandler(&fakeClientProfileService{})
	r.PUT("/api/v1/manage/client/profile", h.UpdateProfile)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/manage/client/profile", strings.NewReader(`{"username":"u","email":"e@x.com"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestHandler_GetProfile_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// No middleware to set userID
	h := v1.NewClientProfileHandler(&fakeClientProfileService{})
	r.GET("/api/v1/manage/client/profile", h.GetProfile)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/manage/client/profile", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestHandler_UpdatePassword_SuccessAndLogout(t *testing.T) {
	setupTestConfig()
	engine := newEngineWithProfileHandler(&fakeClientProfileService{})

	// Generate a token to simulate login state
	j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
	token, _ := j.GenerateToken(1, "client")

	body := `{"old_password":"old","new_password":"newpass"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/manage/client/password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Verify token is blocked
	if !global.JWTBlocklist.IsBlocked(token) {
		t.Fatal("token should be blocked after password update")
	}
}

func TestHandler_UpdatePassword_ServiceError(t *testing.T) {
	setupTestConfig()
	engine := newEngineWithProfileHandler(&fakeClientProfileService{
		updatePasswordErr: errors.New("service error"),
	})

	// Generate a token to simulate login state
	j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
	token, _ := j.GenerateToken(1, "client")

	body := `{"old_password":"old","new_password":"newpass"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/manage/client/password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// --- New Tests ---

func TestService_GetProfile_Success(t *testing.T) {
	mockClientRepo := &fakeClientRepo{
		getByIDRes: &manage.Client{
			Model:          manage.Client{}.Model,
			ClientUsername: "testuser",
		},
	}
	mockBrandRepo := &fakeBrandRepo{
		countByClientIDRes: 5,
		countDevicesRes:    20,
	}
	mockDeviceModelRepo := &fakeDeviceModelRepo{
		countByClientIDRes: 3,
	}
	mockBenefitRepo := &fakeBenefitRepo{
		getClientBenefitRes: &manage.ClientBenefit{BenefitName: "VIP"},
	}

	svc := managesvc.NewClientProfileService(mockClientRepo, mockBrandRepo, mockDeviceModelRepo, mockBenefitRepo)

	resp, err := svc.GetProfile(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.BrandCount != 5 {
		t.Errorf("expected brand count 5, got %d", resp.BrandCount)
	}
	if resp.DeviceTypeCount != 3 {
		t.Errorf("expected device type count 3, got %d", resp.DeviceTypeCount)
	}
	if resp.DeviceCount != 20 {
		t.Errorf("expected device count 20, got %d", resp.DeviceCount)
	}
}

func TestHandler_GetProfile_Success(t *testing.T) {
	setupTestConfig()
	mockSvc := &fakeClientProfileService{
		getProfileRes: &response.ClientProfileResponse{
			ClientUsername: "test",
			BrandCount:     1,
		},
	}
	engine := newEngineWithProfileHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/manage/client/profile", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"brand_count":1`) {
		t.Errorf("expected response to contain brand_count:1, got %s", w.Body.String())
	}
}

func TestHandler_GetProfile_ServiceError(t *testing.T) {
	setupTestConfig()
	mockSvc := &fakeClientProfileService{
		getProfileErr: errors.New("service error"),
	}
	engine := newEngineWithProfileHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/manage/client/profile", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}
