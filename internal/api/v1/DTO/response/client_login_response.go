package response

import "time"

type ClientLoginResponse struct {
	Token string         `json:"token"`
	User  ClientResponse `json:"user"`
}

type ClientResponse struct {
	ID             uint      `json:"id"`
	ClientUsername string    `json:"client_username"`
	ClientEmail    string    `json:"client_email"`
	Status         int       `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}
