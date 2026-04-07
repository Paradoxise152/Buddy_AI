package manage

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 用户表 - 最终用户，在App中注册并登录使用

type User struct {
	gorm.Model
	// UserID removed, use gorm.Model.ID
	Username string `json:"username" gorm:"type:varchar(100);not null;uniqueIndex;comment:用户名"`
	Password string `json:"-" gorm:"type:varchar(255);not null;comment:密码（加密存储）"`
	Email    string `json:"email" gorm:"type:varchar(100);not null;uniqueIndex;comment:邮箱"`
}

func (User) TableName() string {
	return "asp_users"
}

// SetPassword 加密并设置密码
func (u *User) SetPassword(plainPwd string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}

// CheckPassword 校验明文密码是否正确
func (u *User) CheckPassword(plainPwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(plainPwd))
	return err == nil
}
