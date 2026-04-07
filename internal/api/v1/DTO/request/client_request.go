package request

type ClientCreateRequest struct {
	ClientUsername string `json:"client_username" binding:"required"`
	ClientEmail    string `json:"client_email" binding:"required,email"`
	PlainPassword  string `json:"plain_password" binding:"required,min=6"`
	XiaozhiUserID  uint   `json:"xiaozhi_user_id" binding:"omitempty,min=1"`
}

type ClientUpdateRequest struct {
	ClientUsername string `json:"client_username" binding:"omitempty"`
	ClientEmail    string `json:"client_email" binding:"omitempty,email"`
	NewPassword    string `json:"new_password" binding:"omitempty,min=6"`
}
