package response

type ClientProfileResponse struct {
	ClientUsername  string `json:"client_username"`
	ClientEmail     string `json:"client_email"`
	BrandCount      int64  `json:"brand_count"`
	DeviceTypeCount int64  `json:"device_type_count"`
	DeviceCount     int64  `json:"device_count"`
}
