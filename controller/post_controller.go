package controller

import (
	"blog/request"
	"blog/response"
	"blog/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	svc *service.PostService
}

func NewPostController(svc *service.PostService) *PostController {
	return &PostController{svc: svc}
}

// CreatePost godoc
// @Summary      创建文章
// @Description  已认证用户创建新文章，需提供标题和内容
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      request.CreatePostRequest  true  "创建文章请求体"
// @Success      200   {object}  response.Response      "创建成功"
// @Failure      400   {object}  response.Response      "请求参数错误"
// @Failure      401   {object}  response.Response      "未授权"
// @Failure      500   {object}  response.Response      "服务器内部错误"
// @Router       /api/post [post]
func (ctrl *PostController) CreatePost(c *gin.Context) {
	// 假设 JWT 中间件已经将 userID 注入到了 context 中
	userID, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, 401, "未授权")
		return
	}

	var req request.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}

	_, err := ctrl.svc.CreatePost(userID.(uint), &req)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, nil)

}

// QueryPost 获取文章详情
// @Summary      获取文章详情
// @Description  根据文章ID获取单篇文章的详细信息，包含作者信息
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                    true  "文章ID"  minimum(1)  example(1)
// @Success      200   {object}  response.Response{data=response.PostResponse}      "查询成功"
// @Failure      400   {object}  response.Response      "无效的文章ID"
// @Failure      404   {object}  response.Response      "文章不存在"
// @Failure      500   {object}  response.Response      "服务器内部错误"
// @Router       /api/post/{id} [get]
func (ctrl *PostController) QueryPost(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "无效的文章ID"+err.Error())
		return
	}

	post, err := ctrl.svc.QueryPost(uint(id))
	if err != nil {
		if err == service.ErrPostNotFound {
			response.Fail(c, http.StatusNotFound, 404, "文章不存在"+err.Error())
			return
		}
		response.Fail(c, http.StatusInternalServerError, 500, "服务器错误"+err.Error())
		return
	}

	response.Success(c, response.ToPostResponse(post))
}

// QueryPosts 获取文章列表
// @Summary      获取文章列表
// @Description  分页获取所有文章列表，按创建时间倒序排列
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page       query     int                false  "页码"       minimum(1)   default(1)   example(1)
// @Param        page_size  query     int                false  "每页数量"   minimum(1)   default(10)  example(10)
// @Success      200        {object}  response.Response{data=response.PostListResponse} "查询成功，包含 total 和 items 字段"
// @Failure      500        {object}  response.Response       "获取列表失败"
// @Router       /api/post [get]
func (ctrl *PostController) QueryPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	posts, total, err := ctrl.svc.QueryPosts(page, pageSize)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "获取列表失败"+err.Error())
		return
	}

	var responses []*response.PostResponse
	for _, p := range posts {
		responses = append(responses, response.ToPostResponse(&p))
	}

	response.Success(c, response.PostListResponse{
		List:     responses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// UpdatePost 更新文章
// @Summary      更新文章
// @Description  仅文章作者本人可更新自己的文章，支持部分更新
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                     true  "文章ID"  minimum(1)  example(1)
// @Param        body  body      request.UpdatePostRequest   true  "更新文章请求体"
// @Success      200   {object}  response.Response       "更新成功"
// @Failure      400   {object}  response.Response       "请求参数错误或无效ID"
// @Failure      401   {object}  response.Response       "未授权"
// @Failure      403   {object}  response.Response       "无权修改此文章"
// @Failure      404   {object}  response.Response       "文章不存在"
// @Failure      500   {object}  response.Response       "服务器内部错误"
// @Router       /api/post/{id} [put]
func (ctrl *PostController) UpdatePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, http.StatusUnauthorized, "未授权")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, http.StatusBadRequest, "无效的文章ID"+err.Error())
		return
	}

	var req request.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, http.StatusBadRequest, "请求参数错误或无效ID"+err.Error())
		return
	}

	err = ctrl.svc.UpdatePost(userID.(uint), uint(id), &req)
	if err != nil {
		if err == service.ErrPostNotFound {
			response.Fail(c, http.StatusNotFound, http.StatusNotFound, "文章不存在"+err.Error())
		} else if err == service.ErrPermissionDenied {
			response.Fail(c, http.StatusForbidden, http.StatusForbidden, "无权修改此文章"+err.Error())
		} else {
			response.Fail(c, http.StatusInternalServerError, http.StatusInternalServerError, "更新失败"+err.Error())
		}
		return
	}
	response.Success(c, nil)
}

// DeletePost 删除文章
// @Summary      删除文章
// @Description  仅文章作者本人可删除自己的文章（软删除）
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                true  "文章ID"  minimum(1)  example(1)
// @Success      200   {object}  response.Response  "删除成功"
// @Failure      400   {object}  response.Response  "无效的文章ID"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      403   {object}  response.Response  "无权删除此文章"
// @Failure      404   {object}  response.Response  "文章不存在"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /api/post/{id} [delete]
func (ctrl *PostController) DeletePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, http.StatusUnauthorized, "未授权")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, http.StatusBadRequest, "无效的文章ID")
		return
	}

	err = ctrl.svc.DeletePost(userID.(uint), uint(id))
	if err != nil {
		if err == service.ErrPostNotFound {
			response.Fail(c, http.StatusNotFound, http.StatusNotFound, "文章不存在")
		} else if err == service.ErrPermissionDenied {
			response.Fail(c, http.StatusForbidden, http.StatusForbidden, "无权删除此文章")
		} else {
			response.Fail(c, http.StatusInternalServerError, http.StatusInternalServerError, "删除失败")
		}
		return
	}
	response.Success(c, nil)
}
