package common

import (
	"gorm.io/gorm"
)

// Page 分页请求参数
type Page struct {
	Page     int    `json:"page" form:"page"`           // 页码，从1开始
	PageSize int    `json:"page_size" form:"page_size"` // 每页数量
	Sort     string `json:"sort" form:"sort"`           // 排序字段
	Desc     bool   `json:"desc" form:"desc"`           // 是否降序
}

// GetOffset 获取偏移量
func (p *Page) GetOffset() int {
	if p.Page < 1 {
		return 0
	}
	return (p.Page - 1) * p.GetLimit()
}

// GetLimit 获取每页数量
func (p *Page) GetLimit() int {
	if p.PageSize < 1 {
		return 10 // 默认每页10条
	}
	if p.PageSize > 100 {
		return 100 // 最大每页100条
	}
	return p.PageSize
}

// Paginate GORM Scope 分页
func (p *Page) Paginate() func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if p.Sort != "" {
			order := p.Sort
			if p.Desc {
				order += " desc"
			}
			db = db.Order(order)
		}
		return db.Offset(p.GetOffset()).Limit(p.GetLimit())
	}
}

// PageResult 分页结果
type PageResult[T any] struct {
	List     []T   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}
