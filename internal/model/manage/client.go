package manage

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

/*
客户表
包含客户的权益信息和在小智系统关联的用户信息
*/
type Client struct {
	gorm.Model
	ClientUsername string `json:"client_username" gorm:"type:varchar(100);not null;comment:客户用户名"`
	ClientPassword string `json:"-" gorm:"type:varchar(255);not null;comment:客户密码（加密存储）"`
	ClientEmail    string `json:"client_email" gorm:"type:varchar(100);not null;comment:客户邮箱"`
	Status         int    `json:"status" gorm:"type:tinyint;default:1;comment:状态 1:启用 2:禁用"`
	XiaozhiUserID  uint   `json:"xiaozhi_user_id" gorm:"not null;comment:客户关联的小智用户ID"`
}

func (Client) TableName() string {
	return "asp_clients"
}

// SetPassword 加密并设置密码
func (u *Client) SetPassword(plainPwd string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.ClientPassword = string(hash)
	return nil
}

// CheckPassword 校验明文密码是否正确
func (u *Client) CheckPassword(plainPwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.ClientPassword), []byte(plainPwd))
	return err == nil
}
