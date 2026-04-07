package request

// RegisterRequest 注册请求参数
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"email"`
}

// LoginRequest 登录请求参数
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AdminUpdatePasswordRequest 管理员更新密码请求
type AdminUpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required" example:"old_password123"`
	NewPassword string `json:"new_password" binding:"required,min=6" example:"new_password123"`
}

// ChangePasswordRequest 修改密码请求参数
type ChangePasswordRequest = AdminUpdatePasswordRequest

// AdminUpdateProfileRequest 管理员更新个人信息请求
type AdminUpdateProfileRequest struct {
	Username string `json:"username" binding:"required" example:"new_username"`
	Email    string `json:"email" binding:"required,email" example:"new_email@example.com"`
}
