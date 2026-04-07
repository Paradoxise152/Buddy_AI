package common

import (
	"ASP/internal/model/common"
	service "ASP/internal/service/common"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	service *service.UploadService
}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{
		service: service.NewUploadService(),
	}
}

// UploadFile handles file upload
// @Summary      上传文件
// @Description  通用文件上传接口，基于业务类型上传至腾讯云 COS。
// @Description  支持的业务类型 (biz_type):
// @Description  - agent_avatar: 智能体头像 (限制: 2MB, jpg/png)
// @Description  - agent_emotion: 智能体表情包 (限制: 5MB, jpg/png)
// @Description  - user_audio: 用户语音 (限制: 20MB, mp3/wav/m4a)
// @Description  - example_audio: 示例文频 (限制: 10MB, mp3/wav, 仅管理员)
// @Description  - brand_logo: 品牌Logo (限制: 2MB, jpg/png, 管理员/客户可用)
// @Description  - device_model_image: 设备类型样例图 (限制: 5MB, jpg/png, 管理员/客户可用)
// @Tags         Common
// @Accept       multipart/form-data
// @Produce      json
// @Param        file      formData  file    true  "要上传的文件"
// @Param        biz_type  formData  string  true  "业务类型: agent_avatar, agent_emotion, user_audio, example_audio"
// @Param        ref_id    formData  string  false "关联ID (可选)。目前仅作为元数据传递，实际存储路径已改为基于当前登录用户ID生成，不再依赖此字段，但建议保留以备未来扩展。"
// @Success      200       {object}  common.UploadResponse "上传成功"
// @Failure      400       {object}  map[string]string "参数错误或文件校验失败"
// @Failure      401       {object}  map[string]string "未授权"
// @Failure      500       {object}  map[string]string "服务器内部错误"
// @Router       /common/upload [post]
func (h *UploadHandler) UploadFile(c *gin.Context) {
	// 1. Get file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}

	// 2. Get biz_type
	bizTypeStr := c.PostForm("biz_type")
	if bizTypeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "biz_type is required"})
		return
	}
	bizType := common.BizType(bizTypeStr)

	// 3. Get ref_id (optional)
	refID := c.PostForm("ref_id")

	// 4. Get user info from context (set by JWT middleware)
	userIDVal, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID := userIDVal.(uint)

	roleVal, _ := c.Get("role")
	role, _ := roleVal.(string)

	// 5. Call service
	result, err := h.service.UploadFile(c.Request.Context(), file, bizType, refID, userID, role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
