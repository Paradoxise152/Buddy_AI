// 前端分页 DTO 定义：
// - PaginationRequest：前端请求参数，支持 form/json 绑定与基础校验
// - ToModel：转换为后端通用分页模型 common.Page，用于仓储查询
// - PaginationMeta：响应中的分页元信息（页码、每页数量、总数）
// - PageResult[T]：统一分页响应结构，包含数据列表与分页元信息
package DTO

import "ASP/internal/model/common"

// PaginationRequest 用于接收前端的分页请求参数
// page 从 1 开始；page_size 范围 1~100；sort 为排序字段；desc 表示是否降序
type PaginationRequest struct {
	Page     int    `json:"page" form:"page" binding:"omitempty,min=1"`
	PageSize int    `json:"page_size" form:"page_size" binding:"omitempty,min=1,max=100"`
	Sort     string `json:"sort" form:"sort" binding:"omitempty"`
	Desc     bool   `json:"desc" form:"desc"`
}

// ToModel 将前端请求转换为后端的分页模型，供仓储层使用
func (r PaginationRequest) ToModel() common.Page {
	return common.Page{
		Page:     r.Page,
		PageSize: r.PageSize,
		Sort:     r.Sort,
		Desc:     r.Desc,
	}
}

// SearchRequest 搜索请求参数，在分页基础上增加关键字
type SearchRequest struct {
	PaginationRequest
	Q string `json:"q" form:"q"`
}

// PaginationMeta 返回的分页元信息
type PaginationMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// PageResult 统一分页响应结构
// List 为数据列表；Meta 为分页元信息
type PageResult[T any] struct {
	List []T            `json:"list"`
	Meta PaginationMeta `json:"meta"`
}
