package tests

import (
	"ASP/internal/config"
	"ASP/internal/global"
	"ASP/internal/model/manage"
	repopkg "ASP/internal/repo"
	adminsvc "ASP/internal/service/admin"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeAdminRepo struct {
	usersByID map[uint]*manage.AdminUser
	nextID    uint
}

func newFakeAdminRepo() *fakeAdminRepo {
	return &fakeAdminRepo{
		usersByID: make(map[uint]*manage.AdminUser),
		nextID:    0,
	}
}

func (r *fakeAdminRepo) Create(ctx context.Context, user *manage.AdminUser) error {
	r.nextID++
	user.ID = r.nextID
	r.usersByID[user.ID] = user
	return nil
}

func (r *fakeAdminRepo) Delete(ctx context.Context, id uint) error {
	delete(r.usersByID, id)
	return nil
}

func (r *fakeAdminRepo) UpdatePassword(ctx context.Context, id uint, password string) error {
	u, ok := r.usersByID[id]
	if !ok {
		return repopkg.ErrUserNotFound
	}
	u.Password = password
	return nil
}

func (r *fakeAdminRepo) GetByUsername(ctx context.Context, username string) (*manage.AdminUser, error) {
	for _, u := range r.usersByID {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, repopkg.ErrUserNotFound
}

func (r *fakeAdminRepo) GetByID(ctx context.Context, id uint) (*manage.AdminUser, error) {
	u, ok := r.usersByID[id]
	if !ok {
		return nil, repopkg.ErrUserNotFound
	}
	return u, nil
}

func (r *fakeAdminRepo) GetByEmail(ctx context.Context, email string) (*manage.AdminUser, error) {
	for _, u := range r.usersByID {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, repopkg.ErrUserNotFound
}

func setupJWT() {
	global.Config = &config.Config{
		JWT: config.JWTConfig{
			Secret: "test-secret",
			Expire: 3600,
			Issuer: "asp-test",
		},
	}
}

func TestAdminService_Register_Success(t *testing.T) {
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	u := &manage.AdminUser{
		Username: "alice",
		Email:    "alice@example.com",
		Password: "plain",
	}
	err := svc.Register(ctx, u)
	assert.NoError(t, err)

	stored, err := frepo.GetByUsername(ctx, "alice")
	assert.NoError(t, err)
	if assert.NotNil(t, stored) {
		assert.NotEqual(t, "plain", stored.Password)
		assert.True(t, stored.CheckPassword("plain"))
	}
}

func TestAdminService_Register_UsernameExists(t *testing.T) {
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	u1 := &manage.AdminUser{Username: "bob", Email: "bob@example.com"}
	_ = u1.SetPassword("pass")
	_ = frepo.Create(ctx, u1)

	u2 := &manage.AdminUser{Username: "bob", Email: "bob2@example.com", Password: "x"}
	err := svc.Register(ctx, u2)
	assert.Error(t, err)
	assert.Equal(t, adminsvc.ErrUsernameExists, err)
}

func TestAdminService_Register_EmailExists(t *testing.T) {
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	u1 := &manage.AdminUser{Username: "carl", Email: "carl@example.com"}
	_ = u1.SetPassword("pass")
	_ = frepo.Create(ctx, u1)

	u2 := &manage.AdminUser{Username: "carl2", Email: "carl@example.com", Password: "x"}
	err := svc.Register(ctx, u2)
	assert.Error(t, err)
	assert.Equal(t, adminsvc.ErrEmailExists, err)
}

func TestAdminService_Login_Success(t *testing.T) {
	setupJWT()
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	u := &manage.AdminUser{Username: "dave", Email: "dave@example.com"}
	_ = u.SetPassword("secret")
	_ = frepo.Create(ctx, u)

	got, token, err := svc.Login(ctx, "dave", "secret")
	assert.NoError(t, err)
	assert.NotNil(t, got)
	assert.NotEmpty(t, token)
}

func TestAdminService_Login_WrongPassword(t *testing.T) {
	setupJWT()
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	u := &manage.AdminUser{Username: "erin", Email: "erin@example.com"}
	_ = u.SetPassword("right")
	_ = frepo.Create(ctx, u)

	got, token, err := svc.Login(ctx, "erin", "wrong")
	assert.Nil(t, got)
	assert.Empty(t, token)
	assert.Equal(t, adminsvc.ErrPasswordIncorrect, err)
}

func TestAdminService_Login_UserNotFound(t *testing.T) {
	setupJWT()
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	got, token, err := svc.Login(ctx, "nope", "pwd")
	assert.Nil(t, got)
	assert.Empty(t, token)
	assert.Equal(t, repopkg.ErrUserNotFound, err)
}

func TestAdminService_Remove_Success(t *testing.T) {
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	u := &manage.AdminUser{Username: "frank", Email: "frank@example.com"}
	_ = u.SetPassword("p")
	_ = frepo.Create(ctx, u)

	err := svc.Remove(ctx, u.ID)
	assert.NoError(t, err)
	_, err = frepo.GetByID(ctx, u.ID)
	assert.Equal(t, repopkg.ErrUserNotFound, err)
}

func TestAdminService_ChangePassword_Success(t *testing.T) {
	frepo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(frepo)
	ctx := context.Background()

	u := &manage.AdminUser{Username: "gary", Email: "gary@example.com"}
	_ = u.SetPassword("old")
	_ = frepo.Create(ctx, u)

	err := svc.ChangePassword(ctx, u.ID, "old", "new")
	assert.NoError(t, err)

	stored, _ := frepo.GetByID(ctx, u.ID)
	if assert.NotNil(t, stored) {
		assert.True(t, stored.CheckPassword("new"))
		assert.False(t, stored.CheckPassword("old"))
	}
}

func TestAdminService_ChangePassword_WrongOld(t *testing.T) {
	repo := newFakeAdminRepo()
	svc := adminsvc.NewAdminUserService(repo)
	ctx := context.Background()

	u := &manage.AdminUser{Username: "henry", Email: "henry@example.com"}
	_ = u.SetPassword("old")
	_ = repo.Create(ctx, u)

	err := svc.ChangePassword(ctx, u.ID, "mismatch", "new")
	assert.Equal(t, adminsvc.ErrPasswordIncorrect, err)
}
