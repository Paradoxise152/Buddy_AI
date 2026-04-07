package main

import (
	"ASP/internal/initialize"
)

// @title           ASP API
// @version         1.0
// @description     This is a sample server for ASP.
// @termsOfService  http://swagger.io/terms/

// @contact.name    API Support
// @contact.url     http://www.swagger.io/support
// @contact.email   support@swagger.io

// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html

// @host            localhost:8080
// @BasePath        /api/v1
func main() {
	// 统一初始化入口
	initialize.StartServer()
}
