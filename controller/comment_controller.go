package controller

import (
	"blog/apperr"
	"blog/request"
	"blog/response"
	"blog/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentController struct {
	svc service.CommentService
}

func NewCommentController(svc service.CommentService) *CommentController {
	return &CommentController{svc: svc}
}

// CreateComment godoc
// @Summary      发表评论
// @Description  已认证用户对指定文章发表评论
// @Tags         评论管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                         true  "文章ID"  minimum(1)  example(1)
// @Param        body  body      request.CreateCommentRequest    true  "评论内容"
// @Success      201   {object}  response.Response         "评论创建成功"
// @Failure      400   {object}  response.Response           "请求参数错误"
// @Failure      401   {object}  response.Response           "未授权"
// @Failure      404   {object}  response.Response           "文章不存在"
// @Failure      500   {object}  response.Response           "服务器内部错误"
// @Router       /api/posts/{id}/comments [post]
func (ctrl *CommentController) CreateComment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, http.StatusUnauthorized, "未授权")
		return
	}
	postId, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, http.StatusBadRequest, "无效的文章ID")
		return
	}
	var req request.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, http.StatusBadRequest, err.Error())
		return
	}

	_, err = ctrl.svc.CreateComment(userID.(uint), uint(postId), &req)
	if err != nil {
		if err == service.ErrPostNotFound {
			response.Fail(c, http.StatusNotFound, http.StatusNotFound, "文章不存在")
			return
		}
		response.Fail(c, http.StatusInternalServerError, http.StatusInternalServerError, "评论创建失败")
		return
	}
	response.Success(c, nil)
}

// GetComments godoc
// @Summary      获取文章评论列表
// @Description  分页获取指定文章下的所有评论，按时间正序排列
// @Tags         评论管理
// @Accept       json
// @Produce      json
// @Param        id         path      int                       true   "文章ID"     minimum(1)  example(1)
// @Param        page       query     int                       false  "页码"       minimum(1)  default(1)   example(1)
// @Param        page_size  query     int                       false  "每页数量"   minimum(1)  default(20)  example(20)
// @Success      200        {object}  response.Response{data=response.CommentListResponse}    "查询成功，包含 total 和 items"
// @Failure      400        {object}  response.Response         "无效的文章ID"
// @Failure      404        {object}  response.Response         "文章不存在"
// @Failure      500        {object}  response.Response         "服务器内部错误"
// @Router       /api/posts/{id}/comments [get]
func (ctrl *CommentController) GetComments(c *gin.Context) {
	// 解析文章ID
	postID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		//response.Fail(c, http.StatusBadRequest, http.StatusBadRequest, "无效的文章ID"+err.Error())
		c.Error(apperr.ErrInvalidParams.WithErr(err))
		return
	}

	// 分页参数
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// 调用 Service
	comments, total, err := ctrl.svc.GetCommentsByPostID(uint(postID), page, pageSize)
	if err != nil {
		if err == apperr.ErrPostNotFound {
			//response.Fail(c, http.StatusNotFound, http.StatusNotFound, "文章不存在")
			c.Error(apperr.ErrPostNotFound)
			return
		}
		response.Fail(c, http.StatusInternalServerError, http.StatusInternalServerError, "获取评论失败")
		return
	}

	// 转换为 Response DTO
	var responses []*response.CommentResponse
	for i := range comments {
		responses = append(responses, response.ToCommentResponse(&comments[i]))
	}

	response.Success(c, response.CommentListResponse{
		List:     responses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}
