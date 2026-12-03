package controller

import (
	"blog/response"
	"blog/service"
	"net/http"

	"blog/request"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	svc *service.UserService
}

func NewUserController(svc *service.UserService) *UserController {
	return &UserController{svc: svc}
}

//注册

// Login 用户登录
// @Summary      用户登录
// @Description  使用邮箱和密码登录，返回 JWT Token
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        body  body      request.LoginRequest  true  "登录信息"
// @Success      200   {object}  response.Response{data=response.LoginResponse}  "登录成功"
// @Failure      400   {object}  response.Response  "参数错误"
// @Failure      401   {object}  response.Response  "邮箱或密码错误"
// @Router       /auth/login [post]
func (ctrl *UserController) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误: "+err.Error())
		return
	}
	user, token, err := ctrl.svc.Login(req.Email, req.Password)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, 401, err.Error())
		return
	}
	response.Success(c, response.LoginResponse{
		User: response.UserInfo{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
		Token: token,
	})
}

// Create 创建用户
// @Summary      创建用户
// @Description  注册新用户账号
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        body  body      request.CreateUserRequest  true  "用户信息"
// @Success      200   {object}  response.Response{data=models.User}  "创建成功"
// @Failure      400   {object}  response.Response  "参数错误或邮箱已存在"
// @Router       /auth/register [post]
func (ctrl *UserController) Create(c *gin.Context) {
	var req request.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	user, err := ctrl.svc.CreateUser(req.Name, req.Email, req.Password)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, user)
}
