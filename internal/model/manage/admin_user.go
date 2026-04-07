package manage

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AdminUser struct {
	gorm.Model
	Username string `json:"username" gorm:"type:varchar(100);not null;uniqueIndex;comment:用户名"`
	Email    string `json:"email" gorm:"type:varchar(100);not null;uniqueIndex;comment:邮箱"`
	Password string `json:"-" gorm:"type:varchar(255);not null;comment:加密密码"`
}

func (AdminUser) TableName() string {
	return "asp_admin_users"
}

// SetPassword 加密并设置密码
func (u *AdminUser) SetPassword(plainPwd string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}

// CheckPassword 校验明文密码是否正确
func (u *AdminUser) CheckPassword(plainPwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(plainPwd))
	return err == nil
}
