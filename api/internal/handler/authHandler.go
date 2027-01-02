package handler

import (
	"errors"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/pkg"
	"planet/internal/service"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type AuthHandler interface {
	CreateUser(c *gin.Context)
	CreateOAuthUser(c *gin.Context)
	CheckUsername(c *gin.Context)
	Login(c *gin.Context)
	LoginTestAccount(c *gin.Context)
	OauthLogin(c *gin.Context)
	Refresh(c *gin.Context)
	Logout(c *gin.Context)
}

type authHandler struct {
	authSvc     service.AuthService
	imageUpload bool
}

func NewAuthHandler(authSvc service.AuthService, imageUpload bool) AuthHandler {
	return &authHandler{authSvc: authSvc, imageUpload: imageUpload}
}

func (h *authHandler) CreateUser(c *gin.Context) {
	if !parseProfileForm(c) {
		return
	}

	req := dto.CreateUserRequest{
		Username:      c.PostForm("username"),
		Nickname:      c.PostForm("nickname"),
		Password:      c.PostForm("password"),
		OrbitApproval: c.PostForm("orbitApproval") == "true",
		AgreeTerms:    c.PostForm("agreeTerms") == "true",
		AgreePrivacy:  c.PostForm("agreePrivacy") == "true",
	}

	if len(req.Username) < 4 || len(req.Username) > 20 {
		pkg.Fail(c, errcode.UsernameLength)
		return
	}
	if n := utf8.RuneCountInString(req.Nickname); n < 2 || n > 20 {
		pkg.Fail(c, errcode.NicknameLength)
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		pkg.Fail(c, errcode.PasswordLength)
		return
	}

	// 이미지는 선택 사항이다. 첨부했다면 형식과 크기 검사를 통과해야 한다.
	image, ok := readProfileImage(c, h.imageUpload)
	if !ok {
		return
	}
	req.ProfileImage = image

	user, err := h.authSvc.CreateUser(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.SignupFailed)
		return
	}

	pkg.Success(c, 201, user)
}

func (h *authHandler) CreateOAuthUser(c *gin.Context) {
	if !parseProfileForm(c) {
		return
	}

	req := dto.CreateOAuthUserRequest{
		Username:      c.PostForm("username"),
		Nickname:      c.PostForm("nickname"),
		OrbitApproval: c.PostForm("orbitApproval") == "true",
		AgreeTerms:    c.PostForm("agreeTerms") == "true",
		AgreePrivacy:  c.PostForm("agreePrivacy") == "true",
	}

	if len(req.Username) < 4 || len(req.Username) > 20 {
		pkg.Fail(c, errcode.UsernameLength)
		return
	}
	if n := utf8.RuneCountInString(req.Nickname); n < 2 || n > 20 {
		pkg.Fail(c, errcode.NicknameLength)
		return
	}

	req.TempToken = bearerToken(c)

	// 이미지는 선택 사항이다. 첨부했다면 형식과 크기 검사를 통과해야 한다.
	image, ok := readProfileImage(c, h.imageUpload)
	if !ok {
		return
	}
	req.ProfileImage = image

	tokens, err := h.authSvc.CreateOAuthUser(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.SignupFailed)
		return
	}

	pkg.Success(c, 201, tokens)
}

func (h *authHandler) CheckUsername(c *gin.Context) {
	var req dto.CheckUsernameRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}

	res, err := h.authSvc.IsUsernameAvailable(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.UsernameCheckFailed)
		return
	}

	pkg.Success(c, 200, res)
}

func (h *authHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}

	res, err := h.authSvc.Login(c.Request.Context(), &req)
	if err != nil {
		failLogin(c, err)
		return
	}
	pkg.Success(c, 200, res)
}

func (h *authHandler) LoginTestAccount(c *gin.Context) {
	var req dto.TestLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}

	tokens, err := h.authSvc.LoginTestAccount(c.Request.Context(), &req)
	if err != nil {
		failLogin(c, err)
		return
	}
	pkg.Success(c, 200, tokens)
}

func (h *authHandler) OauthLogin(c *gin.Context) {
	var req dto.OauthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}

	res, err := h.authSvc.OauthLogin(c.Request.Context(), &req)
	if err != nil {
		failLogin(c, err)
		return
	}
	pkg.Success(c, 200, res)
}

func failLogin(c *gin.Context, err error) {
	var disabled *service.AccountDisabledError
	if errors.As(err, &disabled) {
		pkg.FailWith(c, errcode.AccountDisabled, gin.H{"reason": disabled.Reason})
		return
	}
	pkg.FailErr(c, err, errcode.LoginFailed)
}

func (h *authHandler) Refresh(c *gin.Context) {
	res, err := h.authSvc.Refresh(c.Request.Context(), bearerToken(c))
	if err != nil {
		// 401을 주면 웹이 로그아웃으로 처리하므로 일시적인 장애와 구분한다.
		pkg.FailErr(c, err, errcode.RefreshFailed)
		return
	}
	pkg.Success(c, 200, res)
}

func (h *authHandler) Logout(c *gin.Context) {
	if err := h.authSvc.Logout(c.Request.Context(), bearerToken(c)); err != nil {
		pkg.FailErr(c, err, errcode.LogoutFailed)
		return
	}
	c.Status(204)
}

func bearerToken(c *gin.Context) string {
	return strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
}
