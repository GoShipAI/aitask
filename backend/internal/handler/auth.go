package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/xiaobei/aitask/internal/dto"
	"github.com/xiaobei/aitask/internal/service"
	"github.com/xiaobei/aitask/pkg/response"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

// WeChatLogin 微信小程序登录
// @Summary 微信小程序登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.WeChatLoginRequest true "登录请求"
// @Success 200 {object} response.Response
// @Router /api/auth/wechat/login [post]
func (h *AuthHandler) WeChatLogin(c *gin.Context) {
	var req dto.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.InvalidParams(c, err.Error())
		return
	}

	authService := service.NewAuthService()
	result, err := authService.WeChatLogin(c.Request.Context(), req.Code)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, result)
}

// WeChatH5Login 微信公众号H5登录
// @Summary 微信公众号H5登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.WeChatLoginRequest true "登录请求"
// @Success 200 {object} response.Response
// @Router /api/auth/wechat/h5/login [post]
func (h *AuthHandler) WeChatH5Login(c *gin.Context) {
	var req dto.WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.InvalidParams(c, err.Error())
		return
	}

	authService := service.NewAuthService()
	result, err := authService.WeChatH5Login(c.Request.Context(), req.Code)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, result)
}

// Register 用户名密码注册
// @Summary 用户名密码注册
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "注册请求"
// @Success 200 {object} response.Response
// @Router /api/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.InvalidParams(c, err.Error())
		return
	}

	authService := service.NewAuthService()
	result, err := authService.Register(c.Request.Context(), req.Username, req.Password, req.Nickname)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, result)
}

// Login 用户名密码登录
// @Summary 用户名密码登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "登录请求"
// @Success 200 {object} response.Response
// @Router /api/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.InvalidParams(c, err.Error())
		return
	}

	authService := service.NewAuthService()
	result, err := authService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, result)
}
