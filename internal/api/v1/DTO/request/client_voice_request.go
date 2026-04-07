package request

import (
	DTO "ASP/internal/api/v1/DTO/common"
)

type ClientVoiceListRequest struct {
	DTO.PaginationRequest
}

type ClientVoiceSearchRequest struct {
	DTO.SearchRequest
}
