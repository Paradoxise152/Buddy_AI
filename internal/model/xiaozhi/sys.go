package xiaozhi

import "time"

type SysDictData struct {
	ID         int64      `gorm:"primaryKey;type:bigint;comment:id" json:"id"`
	DictTypeID int64      `gorm:"type:bigint;not null;uniqueIndex:uk_dict_type_value;comment:字典类型ID" json:"dict_type_id"`
	DictLabel  string     `gorm:"type:varchar(255);not null;comment:字典标签" json:"dict_label"`
	DictValue  *string    `gorm:"type:varchar(255);uniqueIndex:uk_dict_type_value;comment:字典值" json:"dict_value"`
	Remark     *string    `gorm:"type:varchar(255);comment:备注" json:"remark"`
	Sort       *uint      `gorm:"type:int unsigned;comment:排序;index:idx_sort" json:"sort"`
	Creator    *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater    *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (SysDictData) TableName() string {
	return "sys_dict_data"
}

type SysDictType struct {
	ID         int64      `gorm:"primaryKey;type:bigint;comment:id" json:"id"`
	DictType   string     `gorm:"type:varchar(100);not null;uniqueIndex:dict_type;comment:字典类型" json:"dict_type"`
	DictName   string     `gorm:"type:varchar(255);not null;comment:字典名称" json:"dict_name"`
	Remark     *string    `gorm:"type:varchar(255);comment:备注" json:"remark"`
	Sort       *uint      `gorm:"type:int unsigned;comment:排序" json:"sort"`
	Creator    *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater    *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (SysDictType) TableName() string {
	return "sys_dict_type"
}

type SysParams struct {
	ID         int64      `gorm:"primaryKey;type:bigint;comment:id" json:"id"`
	ParamCode  *string    `gorm:"type:varchar(100);uniqueIndex:uk_param_code;comment:参数编码" json:"param_code"`
	ParamValue *string    `gorm:"type:varchar(2000);comment:参数值" json:"param_value"`
	ValueType  *string    `gorm:"type:varchar(20);default:string;comment:值类型：string-字符串，number-数字，boolean-布尔，array-数组" json:"value_type"`
	ParamType  *int       `gorm:"type:tinyint unsigned;default:1;comment:类型   0：系统参数   1：非系统参数" json:"param_type"`
	Remark     *string    `gorm:"type:varchar(200);comment:备注" json:"remark"`
	Creator    *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater    *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (SysParams) TableName() string {
	return "sys_params"
}

type SysUser struct {
	ID         int64      `gorm:"primaryKey;type:bigint;comment:id" json:"id"`
	Username   string     `gorm:"type:varchar(50);not null;uniqueIndex:uk_username;comment:用户名" json:"username"`
	Password   *string    `gorm:"type:varchar(100);comment:密码" json:"password"`
	SuperAdmin *int       `gorm:"type:tinyint unsigned;comment:超级管理员   0：否   1：是" json:"super_admin"`
	Status     *int       `gorm:"type:tinyint;comment:状态  0：停用   1：正常" json:"status"`
	CreateDate *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater    *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	Creator    *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	UpdateDate *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (SysUser) TableName() string {
	return "sys_user"
}

type SysUserToken struct {
	ID         int64      `gorm:"primaryKey;type:bigint;comment:id" json:"id"`
	UserID     int64      `gorm:"type:bigint;not null;uniqueIndex:user_id;comment:用户id" json:"user_id"`
	Token      string     `gorm:"type:varchar(100);not null;uniqueIndex:token;comment:用户token" json:"token"`
	ExpireDate *time.Time `gorm:"type:datetime;comment:过期时间" json:"expire_date"`
	UpdateDate *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
	CreateDate *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
}

func (SysUserToken) TableName() string {
	return "sys_user_token"
}
