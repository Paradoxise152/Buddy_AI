package response

// LoginResponse 登录响应
type LoginResponse struct {
	Token string            `json:"token"`
	User  AdminUserResponse `json:"user"`
}

// AdminUserResponse 用户信息响应 (脱敏)
type AdminUserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type LogoutResponse struct {
	Msg string `json:"msg"`
}
