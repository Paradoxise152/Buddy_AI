package initialize

import (
	"ASP/internal/global"
	"ASP/pkg/jwt"
	"time"
)

func JWTBlocklist() {
	global.JWTBlocklist = jwt.NewTokenBlocklist()
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			if global.JWTBlocklist != nil {
				global.JWTBlocklist.CleanupExpired()
			}
		}
	}()
}
