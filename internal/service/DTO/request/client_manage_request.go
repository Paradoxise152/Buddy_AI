package request

type ClientIDRequest struct {
	ID uint `json:"id"`
}

type ClientCreateRequest struct {
	ClientUsername string `json:"client_username"`
	ClientEmail    string `json:"client_email"`
	PlainPassword  string `json:"plain_password"`
	XiaozhiUserID  uint   `json:"xiaozhi_user_id"`
}

type ClientUpdateNameRequest struct {
	ID             uint   `json:"id"`
	ClientUsername string `json:"client_username"`
}

type ClientUpdateEmailRequest struct {
	ID          uint   `json:"id"`
	ClientEmail string `json:"client_email"`
}

type ClientUpdatePasswordRequest struct {
	ID          uint   `json:"id"`
	NewPassword string `json:"new_password"`
}

type BrandIDRequest struct {
	ID uint `json:"id"`
}

type BrandCreateRequest struct {
	ClientID         uint   `json:"client_id"`
	BrandName        string `json:"brand_name"`
	BrandDescription string `json:"brand_description"`
	IconURL          string `json:"icon_url"`
}

type BrandUpdateNameRequest struct {
	ID        uint   `json:"id"`
	BrandName string `json:"brand_name"`
}

type BrandUpdateDescriptionRequest struct {
	ID               uint   `json:"id"`
	BrandDescription string `json:"brand_description"`
}

type BrandUpdateIconRequest struct {
	ID      uint   `json:"id"`
	IconURL string `json:"icon_url"`
}
