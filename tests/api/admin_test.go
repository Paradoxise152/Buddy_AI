package tests

import (
	"ASP/internal/api/v1/admin"
	"ASP/internal/config"
	"ASP/internal/global"
	"ASP/internal/initialize"
	"ASP/internal/middleware"
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	repopkg "ASP/internal/repo"
	svcReq "ASP/internal/service/DTO/request"
	svcResp "ASP/internal/service/DTO/response"
	adminsvc "ASP/internal/service/admin"
	clientsvc "ASP/internal/service/manage"
	"ASP/pkg/jwt"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupAdminTestConfig() {
	global.Config = &config.Config{
		Server: config.ServerConfig{
			Mode: "test",
			Port: 8080,
		},
		JWT: config.JWTConfig{
			Secret: "test-secret",
			Expire: 3600,
			Issuer: "asp-test",
		},
		RateLimit: config.RateLimitConfig{
			Enable: false,
			Limit:  100,
			Burst:  200,
		},
	}
	global.JWTBlocklist = jwt.NewTokenBlocklist()
}

type fakeAdminService struct {
	registerErr error
	loginUser   *manage.AdminUser
	loginToken  string
	loginErr    error
}

func (f *fakeAdminService) Register(_ context.Context, _ *manage.AdminUser) error {
	return f.registerErr
}

func (f *fakeAdminService) Login(_ context.Context, username, password string) (*manage.AdminUser, string, error) {
	_ = username
	_ = password
	return f.loginUser, f.loginToken, f.loginErr
}

func (f *fakeAdminService) Remove(_ context.Context, _ uint) error {
	return nil
}

func (f *fakeAdminService) ChangePassword(_ context.Context, _ uint, _, _ string) error {
	return nil
}

func newEngineWithAdminHandler(srv adminsvc.AdminUserService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api/v1/admin")
	h := admin.NewAdminUserHandler(srv)
	g.POST("/register", h.Register)
	g.POST("/login", h.Login)
	g.POST("/logout", h.Logout)
	return r
}

type fakeClientService struct {
	createRes         *svcResp.ClientDetail
	createErr         error
	updateNameErr     error
	updateEmailErr    error
	updatePasswordErr error

	enableErr          error
	disableErr         error
	deleteErr          error
	getClientRes       *svcResp.ClientDetail
	getClientErr       error
	listRes            []svcResp.ClientSummary
	listTotal          int64
	listErr            error
	searchRes          []svcResp.ClientSummary
	searchTotal        int64
	searchErr          error
	brandCreateRes     *svcResp.BrandDetail
	brandCreateErr     error
	brandUpdateNameErr error
	brandUpdateDescErr error
	brandDeleteErr     error
	brandDetailRes     *svcResp.BrandDetail
	brandDetailErr     error
	brandListRes       []svcResp.BrandSummary
	brandListTotal     int64
	brandListErr       error
	brandSearchRes     []svcResp.BrandSummary
	brandSearchTotal   int64
	brandSearchErr     error
}

func (f *fakeClientService) CreateClient(_ context.Context, _ svcReq.ClientCreateRequest) (*svcResp.ClientDetail, error) {
	return f.createRes, f.createErr
}

func (f *fakeClientService) UpdateClientName(_ context.Context, _ svcReq.ClientUpdateNameRequest) error {
	return f.updateNameErr
}

func (f *fakeClientService) UpdateClientEmail(_ context.Context, _ svcReq.ClientUpdateEmailRequest) error {
	return f.updateEmailErr
}

func (f *fakeClientService) UpdateClientPassword(_ context.Context, _ svcReq.ClientUpdatePasswordRequest) error {
	return f.updatePasswordErr
}

func (f *fakeClientService) EnableClient(_ context.Context, _ svcReq.ClientIDRequest) error {
	return f.enableErr
}

func (f *fakeClientService) DisableClient(_ context.Context, _ svcReq.ClientIDRequest) error {
	return f.disableErr
}

func (f *fakeClientService) DeleteClient(_ context.Context, _ svcReq.ClientIDRequest) error {
	return f.deleteErr
}

func (f *fakeClientService) GetClientByID(_ context.Context, _ uint) (*svcResp.ClientDetail, error) {
	return f.getClientRes, f.getClientErr
}

func (f *fakeClientService) ListClients(_ context.Context, _ common.Page) ([]svcResp.ClientSummary, int64, error) {
	return f.listRes, f.listTotal, f.listErr
}

func (f *fakeClientService) SearchClientsByName(_ context.Context, _ string, _ common.Page) ([]svcResp.ClientSummary, int64, error) {
	return f.searchRes, f.searchTotal, f.searchErr
}

func (f *fakeClientService) ListBrands(_ context.Context, _ common.Page) ([]svcResp.BrandSummary, int64, error) {
	return f.brandListRes, f.brandListTotal, f.brandListErr
}

func (f *fakeClientService) SearchBrandsByName(_ context.Context, _ string, _ common.Page) ([]svcResp.BrandSummary, int64, error) {
	return f.brandSearchRes, f.brandSearchTotal, f.brandSearchErr
}

func (f *fakeClientService) CreateBrand(context.Context, svcReq.BrandCreateRequest) (*svcResp.BrandDetail, error) {
	return f.brandCreateRes, f.brandCreateErr
}

func (f *fakeClientService) UpdateBrandName(context.Context, svcReq.BrandUpdateNameRequest) error {
	return f.brandUpdateNameErr
}

func (f *fakeClientService) UpdateBrandDescription(context.Context, svcReq.BrandUpdateDescriptionRequest) error {
	return f.brandUpdateDescErr
}

func (f *fakeClientService) DeleteBrand(context.Context, svcReq.BrandIDRequest) error {
	return f.brandDeleteErr
}

func (f *fakeClientService) GetBrandByID(context.Context, uint) (*svcResp.BrandDetail, error) {
	return f.brandDetailRes, f.brandDetailErr
}

func (f *fakeClientService) ListBrandsByClient(context.Context, uint, common.Page) ([]svcResp.BrandSummary, int64, error) {
	return f.brandListRes, f.brandListTotal, f.brandListErr
}

func newEngineWithClientHandler(srv clientsvc.ClientManageService, withAdmin bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if withAdmin {
		r.Use(func(c *gin.Context) {
			c.Set("role", "admin")
			c.Next()
		})
	}
	g := r.Group("/api/v1/admin")
	g.Use(middleware.RequireRole(middleware.RoleAdmin))
	h := admin.NewAdminClientHandler(srv)
	clientGroup := g.Group("/client")
	clientGroup.POST("/create", h.Create)
	clientGroup.PUT("/update/:id", h.Update)
	clientGroup.DELETE("/delete/:id", h.Delete)
	clientGroup.GET("/list", h.List)
	clientGroup.GET("/detail/:id", h.Detail)
	clientGroup.POST("/enable/:id", h.Enable)
	clientGroup.POST("/disable/:id", h.Disable)
	clientGroup.GET("/search", h.Search)
	return r
}

func newEngineWithBrandHandler(srv clientsvc.ClientManageService, withAdmin bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if withAdmin {
		r.Use(func(c *gin.Context) {
			c.Set("role", "admin")
			c.Next()
		})
	}
	g := r.Group("/api/v1/admin")
	g.Use(middleware.RequireRole(middleware.RoleAdmin))
	h := admin.NewAdminBrandHandler(srv)
	brandGroup := g.Group("/brand")
	brandGroup.POST("/create", h.Create)
	brandGroup.PUT("/update/:id", h.Update)
	brandGroup.DELETE("/delete/:id", h.Delete)
	brandGroup.GET("/list", h.List)
	brandGroup.GET("/detail/:id", h.Detail)
	brandGroup.GET("/search", h.Search)
	return r
}

type fakeBenefitService struct {
	clientBenefitCreateRes      *svcResp.ClientBenefitDetail
	clientBenefitCreateErr      error
	clientBenefitUpdateNameErr  error
	clientBenefitUpdateDescErr  error
	clientBenefitUpdateQuotaErr error
	clientBenefitUpdatePriceErr error
	clientBenefitEnableErr      error
	clientBenefitDisableErr     error
	clientBenefitDeleteErr      error
	clientBenefitDetailRes      *svcResp.ClientBenefitDetail
	clientBenefitDetailErr      error
	clientBenefitListRes        []svcResp.ClientBenefitSummary
	clientBenefitListTotal      int64
	clientBenefitListErr        error

	userBenefitCreateRes      *svcResp.UserBenefitDetail
	userBenefitCreateErr      error
	userBenefitUpdateNameErr  error
	userBenefitUpdateDescErr  error
	userBenefitUpdateDaysErr  error
	userBenefitUpdateQuotaErr error
	userBenefitUpdatePriceErr error
	userBenefitEnableErr      error
	userBenefitDisableErr     error
	userBenefitDeleteErr      error
	userBenefitDetailRes      *svcResp.UserBenefitDetail
	userBenefitDetailErr      error
	userBenefitListRes        []svcResp.UserBenefitSummary
	userBenefitListTotal      int64
	userBenefitListErr        error

	// Device model benefit fields
	checkDeviceModelBenefitRes *svcResp.DeviceModelBenefitStatus
	checkDeviceModelBenefitErr error
	rechargeDeviceModelRes     *svcResp.RechargeRecordSummary
	rechargeDeviceModelErr     error
	listRechargeRecordsRes     []svcResp.RechargeRecordSummary
	listRechargeRecordsTotal   int64
	listRechargeRecordsErr     error
}

func (f *fakeBenefitService) CreateClientBenefit(_ context.Context, _ svcReq.ClientBenefitCreateRequest) (*svcResp.ClientBenefitDetail, error) {
	return f.clientBenefitCreateRes, f.clientBenefitCreateErr
}
func (f *fakeBenefitService) UpdateClientBenefitName(_ context.Context, _ svcReq.ClientBenefitUpdateNameRequest) error {
	return f.clientBenefitUpdateNameErr
}
func (f *fakeBenefitService) UpdateClientBenefitDescription(_ context.Context, _ svcReq.ClientBenefitUpdateDescriptionRequest) error {
	return f.clientBenefitUpdateDescErr
}
func (f *fakeBenefitService) UpdateClientBenefitQuota(_ context.Context, _ svcReq.ClientBenefitUpdateQuotaRequest) error {
	return f.clientBenefitUpdateQuotaErr
}
func (f *fakeBenefitService) UpdateClientBenefitPrice(_ context.Context, _ svcReq.ClientBenefitUpdatePriceRequest) error {
	return f.clientBenefitUpdatePriceErr
}
func (f *fakeBenefitService) EnableClientBenefit(_ context.Context, _ svcReq.ClientBenefitIDRequest) error {
	return f.clientBenefitEnableErr
}
func (f *fakeBenefitService) DisableClientBenefit(_ context.Context, _ svcReq.ClientBenefitIDRequest) error {
	return f.clientBenefitDisableErr
}
func (f *fakeBenefitService) DeleteClientBenefit(_ context.Context, _ svcReq.ClientBenefitIDRequest) error {
	return f.clientBenefitDeleteErr
}
func (f *fakeBenefitService) GetClientBenefitByID(_ context.Context, _ uint) (*svcResp.ClientBenefitDetail, error) {
	return f.clientBenefitDetailRes, f.clientBenefitDetailErr
}
func (f *fakeBenefitService) ListClientBenefits(_ context.Context, _ common.Page) ([]svcResp.ClientBenefitSummary, int64, error) {
	return f.clientBenefitListRes, f.clientBenefitListTotal, f.clientBenefitListErr
}

func (f *fakeBenefitService) CreateUserBenefit(_ context.Context, _ svcReq.UserBenefitCreateRequest) (*svcResp.UserBenefitDetail, error) {
	return f.userBenefitCreateRes, f.userBenefitCreateErr
}
func (f *fakeBenefitService) UpdateUserBenefitName(_ context.Context, _ svcReq.UserBenefitUpdateNameRequest) error {
	return f.userBenefitUpdateNameErr
}
func (f *fakeBenefitService) UpdateUserBenefitDescription(_ context.Context, _ svcReq.UserBenefitUpdateDescriptionRequest) error {
	return f.userBenefitUpdateDescErr
}
func (f *fakeBenefitService) UpdateUserBenefitValidDays(_ context.Context, _ svcReq.UserBenefitUpdateValidDaysRequest) error {
	return f.userBenefitUpdateDaysErr
}
func (f *fakeBenefitService) UpdateUserBenefitQuota(_ context.Context, _ svcReq.UserBenefitUpdateQuotaRequest) error {
	return f.userBenefitUpdateQuotaErr
}
func (f *fakeBenefitService) UpdateUserBenefitPrice(_ context.Context, _ svcReq.UserBenefitUpdatePriceRequest) error {
	return f.userBenefitUpdatePriceErr
}
func (f *fakeBenefitService) EnableUserBenefit(_ context.Context, _ svcReq.UserBenefitIDRequest) error {
	return f.userBenefitEnableErr
}
func (f *fakeBenefitService) DisableUserBenefit(_ context.Context, _ svcReq.UserBenefitIDRequest) error {
	return f.userBenefitDisableErr
}
func (f *fakeBenefitService) DeleteUserBenefit(_ context.Context, _ svcReq.UserBenefitIDRequest) error {
	return f.userBenefitDeleteErr
}
func (f *fakeBenefitService) GetUserBenefitByID(_ context.Context, _ uint) (*svcResp.UserBenefitDetail, error) {
	return f.userBenefitDetailRes, f.userBenefitDetailErr
}
func (f *fakeBenefitService) ListUserBenefits(_ context.Context, _ common.Page) ([]svcResp.UserBenefitSummary, int64, error) {
	return f.userBenefitListRes, f.userBenefitListTotal, f.userBenefitListErr
}

// Device model benefit methods
func (f *fakeBenefitService) CheckDeviceModelBenefitValidity(_ context.Context, _ svcReq.DeviceModelBenefitCheckRequest) (*svcResp.DeviceModelBenefitStatus, error) {
	return f.checkDeviceModelBenefitRes, f.checkDeviceModelBenefitErr
}

func (f *fakeBenefitService) RechargeDeviceModelBenefit(_ context.Context, _ svcReq.DeviceModelRechargeRequest) (*svcResp.RechargeRecordSummary, error) {
	return f.rechargeDeviceModelRes, f.rechargeDeviceModelErr
}

func (f *fakeBenefitService) ListRechargeRecords(_ context.Context, _ uint, _ common.Page) ([]svcResp.RechargeRecordSummary, int64, error) {
	return f.listRechargeRecordsRes, f.listRechargeRecordsTotal, f.listRechargeRecordsErr
}

func newEngineWithBenefitHandler(svc clientsvc.BenefitService, withAdmin bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if withAdmin {
		r.Use(func(c *gin.Context) {
			c.Set("role", "admin")
			c.Next()
		})
	}
	g := r.Group("/api/v1/admin")
	g.Use(middleware.RequireRole(middleware.RoleAdmin))
	h := admin.NewAdminBenefitHandler(svc)

	// Client Benefit Routes
	cbGroup := g.Group("/client-benefit")
	cbGroup.POST("/create", h.CreateClientBenefit)
	cbGroup.PUT("/update/:id", h.UpdateClientBenefit)
	cbGroup.DELETE("/delete/:id", h.DeleteClientBenefit)
	cbGroup.GET("/list", h.ClientBenefitList)
	cbGroup.GET("/detail/:id", h.ClientBenefitDetail)

	// User Benefit Routes
	ubGroup := g.Group("/user-benefit")
	ubGroup.POST("/create", h.CreateUserBenefit)
	ubGroup.PUT("/update/:id", h.UpdateUserBenefit)
	ubGroup.DELETE("/delete/:id", h.DeleteUserBenefit)
	ubGroup.GET("/list", h.UserBenefitList)
	ubGroup.GET("/detail/:id", h.UserBenefitDetail)

	return r
}

func TestAdminRegister_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithAdminHandler(&fakeAdminService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/register", strings.NewReader("not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminRegister_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithAdminHandler(&fakeAdminService{})
	body := `{"username":"alice","password":"123456","email":"a@x.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "User registered successfully") {
		t.Fatalf("expected success message, got %s", w.Body.String())
	}
}

func TestAdminRegister_InternalError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithAdminHandler(&fakeAdminService{registerErr: errors.New("db")})
	body := `{"username":"alice","password":"123456","email":"a@x.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestAdminLogin_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithAdminHandler(&fakeAdminService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/login", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminLogin_Unauthorized(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithAdminHandler(&fakeAdminService{loginErr: adminsvc.ErrPasswordIncorrect})
	body := `{"username":"bob","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}

	engine2 := newEngineWithAdminHandler(&fakeAdminService{loginErr: repopkg.ErrUserNotFound})
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/login", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	engine2.ServeHTTP(w2, req2)
	if w2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w2.Code)
	}
}

func TestAdminLogin_InternalError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithAdminHandler(&fakeAdminService{loginErr: errors.New("db-fail")})
	body := `{"username":"bob","password":"any"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestAdminLogin_Success(t *testing.T) {
	setupAdminTestConfig()
	u := &manage.AdminUser{Model: manage.AdminUser{}.Model, Username: "c", Email: "c@x.com"}
	engine := newEngineWithAdminHandler(&fakeAdminService{
		loginUser:  u,
		loginToken: "tok123",
	})
	body := `{"username":"c","password":"any"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"token":"tok123"`) {
		t.Fatalf("expected token in response, got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"username":"c"`) || !strings.Contains(w.Body.String(), `"email":"c@x.com"`) {
		t.Fatalf("expected user fields, got %s", w.Body.String())
	}
}

func TestAdminLogout_MissingAuthorizationHeader(t *testing.T) {
	setupAdminTestConfig()
	engine := initialize.Routers()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/logout", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing header, got %d", w.Code)
	}
}

func TestAdminLogout_InvalidHeaderFormat(t *testing.T) {
	setupAdminTestConfig()
	engine := initialize.Routers()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/logout", nil)
	req.Header.Set("Authorization", "Token abc")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid header format, got %d", w.Code)
	}
}

func TestAdminLogout_InvalidToken(t *testing.T) {
	setupAdminTestConfig()
	engine := initialize.Routers()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/logout", nil)
	req.Header.Set("Authorization", "Bearer invalidtoken")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", w.Code)
	}
}

func TestAdminLogout_SuccessAndRevocation(t *testing.T) {
	setupAdminTestConfig()
	engine := initialize.Routers()

	j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
	token, err := j.GenerateToken(1, "admin")
	if err != nil || token == "" {
		t.Fatalf("failed to generate test token: %v", err)
	}

	reqLogout := httptest.NewRequest(http.MethodPost, "/api/v1/admin/logout", nil)
	reqLogout.Header.Set("Authorization", "Bearer "+token)
	wLogout := httptest.NewRecorder()
	engine.ServeHTTP(wLogout, reqLogout)
	if wLogout.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", wLogout.Code)
	}

	reqProtected := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/list", nil)
	reqProtected.Header.Set("Authorization", "Bearer "+token)
	wProtected := httptest.NewRecorder()
	engine.ServeHTTP(wProtected, reqProtected)
	if wProtected.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for revoked token, got %d", wProtected.Code)
	}
}

func TestAdminClientCreate_Forbidden(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, false)
	body := `{"client_username":"u","client_email":"u@x.com","plain_password":"123456"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestAdminClientCreate_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/create", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientCreate_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		createErr: errors.New("svc"),
	}, true)
	body := `{"client_username":"u","client_email":"u@x.com","plain_password":"123456"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestAdminClientCreate_Success(t *testing.T) {
	setupAdminTestConfig()
	detail := &svcResp.ClientDetail{
		ID:             1,
		ClientUsername: "u",
		ClientEmail:    "u@x.com",
		Status:         1,
	}
	engine := newEngineWithClientHandler(&fakeClientService{
		createRes: detail,
	}, true)
	body := `{"client_username":"u","client_email":"u@x.com","plain_password":"123456"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"client_username":"u"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminClientUpdate_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	body := `{}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client/update/abc", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientUpdate_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client/update/1", strings.NewReader("bad-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientUpdate_ServiceErrorOnName(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		updateNameErr: errors.New("name"),
	}, true)
	body := `{"client_username":"newname"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientUpdate_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	body := `{"client_username":"n","client_email":"e@x.com","new_password":"123456"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/client/update/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminClientDelete_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/client/delete/abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientDelete_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		deleteErr: errors.New("del"),
	}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/client/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientDelete_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/client/delete/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminClientList_BindError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/list?page=abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientList_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		listErr: errors.New("list"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientList_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		listRes: []svcResp.ClientSummary{
			{ID: 1, ClientUsername: "u1", ClientEmail: "u1@x.com"},
		},
		listTotal: 1,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/list?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminClientDetail_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/detail/abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientDetail_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		getClientErr: errors.New("detail"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientDetail_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		getClientRes: &svcResp.ClientDetail{
			ID:             1,
			ClientUsername: "u",
			ClientEmail:    "u@x.com",
		},
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/detail/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"client_username":"u"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminClientEnable_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/enable/abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientEnable_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		enableErr: errors.New("enable"),
	}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/enable/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientEnable_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/enable/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminClientDisable_InvalidID(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/disable/abc", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientDisable_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		disableErr: errors.New("disable"),
	}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/disable/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientDisable_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/client/disable/1", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminClientSearch_EmptyKeyword(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/search?q=&page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAdminClientSearch_ServiceError(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		searchErr: errors.New("search"),
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/search?q=key&page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminClientSearch_Success(t *testing.T) {
	setupAdminTestConfig()
	engine := newEngineWithClientHandler(&fakeClientService{
		searchRes: []svcResp.ClientSummary{
			{ID: 1, ClientUsername: "u1"},
		},
		searchTotal: 1,
	}, true)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/client/search?q=key&page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}
