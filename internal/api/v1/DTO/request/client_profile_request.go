package request

// ClientUpdateProfileRequest 客户更新个人信息请求
type ClientUpdateProfileRequest struct {
	Username string `json:"username" binding:"required" example:"new_username"`
	Email    string `json:"email" binding:"required,email" example:"new_email@example.com"`
}

// ClientUpdatePasswordRequest 客户更新密码请求
type ClientUpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required" example:"old_password123"`
	NewPassword string `json:"new_password" binding:"required,min=6" example:"new_password123"`
}
