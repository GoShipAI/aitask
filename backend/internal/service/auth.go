package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/xiaobei/aitask/internal/config"
	"github.com/xiaobei/aitask/internal/middleware"
	"github.com/xiaobei/aitask/internal/model"
	"github.com/xiaobei/aitask/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

type WeChatSession struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// 公众号网页授权返回的 access_token 信息
type WeChatOAuthToken struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
	UnionID      string `json:"unionid"`
	ErrCode      int    `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
}

type LoginResult struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

func (s *AuthService) WeChatLogin(ctx context.Context, code string) (*LoginResult, error) {
	var openID string
	var unionID string

	// Mock login for testing
	if code == "mock_code" {
		openID = "mock_openid_123"
		unionID = ""
	} else {
		// 调用微信接口获取 openid
		session, err := s.getWeChatSession(code)
		if err != nil {
			return nil, err
		}

		if session.ErrCode != 0 {
			return nil, fmt.Errorf("wechat error: %s", session.ErrMsg)
		}

		openID = session.OpenID
		unionID = session.UnionID
	}

	// 查找或创建用户（优先使用 unionid 匹配，实现跨平台账号统一）
	user, err := s.findOrCreateUser(openID, unionID, "miniprogram")
	if err != nil {
		return nil, err
	}

	// 生成 JWT token
	token, err := s.generateToken(user.ID, user.OpenID)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user,
	}, nil
}

func (s *AuthService) getWeChatSession(code string) (*WeChatSession, error) {
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		config.Cfg.WeChat.AppID,
		config.Cfg.WeChat.Secret,
		code,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var session WeChatSession
	if err := json.Unmarshal(body, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

func (s *AuthService) generateToken(userID uint, openID string) (string, error) {
	log.Printf("JWT ExpireHours: %d", config.Cfg.JWT.ExpireHours)
	claims := middleware.Claims{
		UserID: userID,
		OpenID: openID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(config.Cfg.JWT.ExpireHours))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Cfg.JWT.Secret))
}

// WeChatH5Login 公众号网页授权登录（H5端使用）
func (s *AuthService) WeChatH5Login(ctx context.Context, code string) (*LoginResult, error) {
	// 使用公众号的 appid 和 secret 获取 access_token
	oauthToken, err := s.getWeChatOAuthToken(code)
	if err != nil {
		return nil, err
	}

	if oauthToken.ErrCode != 0 {
		return nil, fmt.Errorf("wechat oauth error: %s", oauthToken.ErrMsg)
	}

	// 查找或创建用户（优先使用 unionid 匹配，实现跨平台账号统一）
	user, err := s.findOrCreateUser(oauthToken.OpenID, oauthToken.UnionID, "h5")
	if err != nil {
		return nil, err
	}

	// 生成 JWT token
	token, err := s.generateToken(user.ID, user.OpenID)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user,
	}, nil
}

// getWeChatOAuthToken 获取公众号网页授权的 access_token
func (s *AuthService) getWeChatOAuthToken(code string) (*WeChatOAuthToken, error) {
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		config.Cfg.WeChat.MPAppID,
		config.Cfg.WeChat.MPSecret,
		code,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var oauthToken WeChatOAuthToken
	if err := json.Unmarshal(body, &oauthToken); err != nil {
		return nil, err
	}

	return &oauthToken, nil
}

// Register 用户名密码注册
func (s *AuthService) Register(ctx context.Context, username, password, nickname string) (*LoginResult, error) {
	// 检查用户名是否已存在
	var existingUser model.User
	result := repository.DB.Where("username = ?", username).First(&existingUser)
	if result.Error == nil {
		return nil, errors.New("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %v", err)
	}

	// 创建用户
	user := model.User{
		Username: username,
		Password: string(hashedPassword),
		Nickname: nickname,
	}
	if user.Nickname == "" {
		user.Nickname = username
	}

	if err := repository.DB.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("创建用户失败: %v", err)
	}

	// 生成 JWT token
	token, err := s.generateToken(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user,
	}, nil
}

// Login 用户名密码登录
func (s *AuthService) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	var user model.User
	result := repository.DB.Where("username = ?", username).First(&user)
	if result.Error != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成 JWT token
	token, err := s.generateToken(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user,
	}, nil
}

// findOrCreateUser 查找或创建用户，优先使用 unionid 匹配实现跨平台账号统一
// platform: "miniprogram" 或 "h5"
func (s *AuthService) findOrCreateUser(openID, unionID, platform string) (model.User, error) {
	var user model.User

	// 如果有 unionid，优先用 unionid 查找（实现跨平台账号统一）
	if unionID != "" {
		result := repository.DB.Where("union_id = ?", unionID).First(&user)
		if result.Error == nil {
			// 找到了用户，更新对应平台的 openid（如果需要）
			if platform == "h5" && user.H5OpenID == "" {
				repository.DB.Model(&user).Update("h5_open_id", openID)
				user.H5OpenID = openID
			} else if platform == "miniprogram" && user.OpenID == "" {
				repository.DB.Model(&user).Update("open_id", openID)
				user.OpenID = openID
			}
			return user, nil
		}
	}

	// 用 openid 查找（兼容旧用户）
	var openIDField string
	if platform == "h5" {
		openIDField = "h5_open_id"
	} else {
		openIDField = "open_id"
	}

	result := repository.DB.Where(openIDField+" = ?", openID).First(&user)
	if result.Error == nil {
		// 找到了用户，如果有 unionid 则更新
		if unionID != "" && user.UnionID == "" {
			repository.DB.Model(&user).Update("union_id", unionID)
			user.UnionID = unionID
		}
		return user, nil
	}

	// 创建新用户
	if platform == "h5" {
		user = model.User{
			H5OpenID: openID,
			UnionID:  unionID,
		}
	} else {
		user = model.User{
			OpenID:  openID,
			UnionID: unionID,
		}
	}

	if err := repository.DB.Create(&user).Error; err != nil {
		return user, err
	}

	return user, nil
}
