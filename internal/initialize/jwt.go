package initialize

import (
	"ASP/internal/global"
	"ASP/pkg/jwt"
)

func JWT() jwt.JWT {
	return jwt.NewJWT(
		global.Config.JWT.Secret,
		global.Config.JWT.Expire,
		global.Config.JWT.Issuer,
	)
}
