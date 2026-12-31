package handler

import (
	"errors"
	"planet/internal/dto"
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
		Username:     c.PostForm("username"),
		Nickname:     c.PostForm("nickname"),
		Password:     c.PostForm("password"),
		AgreeTerms:   c.PostForm("agreeTerms") == "true",
		AgreePrivacy: c.PostForm("agreePrivacy") == "true",
	}

	if len(req.Username) < 4 || len(req.Username) > 20 {
		pkg.Fail(c, 400, "username은 4~20자여야 합니다")
		return
	}
	if n := utf8.RuneCountInString(req.Nickname); n < 2 || n > 20 {
		pkg.Fail(c, 400, "nickname은 2~20자여야 합니다")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		pkg.Fail(c, 400, "password는 8~72자여야 합니다")
		return
	}

	// 이미지는 선택 사항이다. 첨부했다면 형식과 크기 검사를 통과해야 한다.
	image, ok := readProfileImage(c, h.imageUpload)
	if !ok {
		return
	}
	req.ProfileImage = image

	user, err := h.authSvc.CreateUser(&req)
	if err != nil {
		failSignup(c, err)
		return
	}

	pkg.Success(c, 201, user)
}

func (h *authHandler) CreateOAuthUser(c *gin.Context) {
	if !parseProfileForm(c) {
		return
	}

	req := dto.CreateOAuthUserRequest{
		Username:     c.PostForm("username"),
		Nickname:     c.PostForm("nickname"),
		AgreeTerms:   c.PostForm("agreeTerms") == "true",
		AgreePrivacy: c.PostForm("agreePrivacy") == "true",
	}

	if len(req.Username) < 4 || len(req.Username) > 20 {
		pkg.Fail(c, 400, "username은 4~20자여야 합니다")
		return
	}
	if n := utf8.RuneCountInString(req.Nickname); n < 2 || n > 20 {
		pkg.Fail(c, 400, "nickname은 2~20자여야 합니다")
		return
	}

	req.TempToken = bearerToken(c)

	// 이미지는 선택 사항이다. 첨부했다면 형식과 크기 검사를 통과해야 한다.
	image, ok := readProfileImage(c, h.imageUpload)
	if !ok {
		return
	}
	req.ProfileImage = image

	tokens, err := h.authSvc.CreateOAuthUser(&req)
	if err != nil {
		failSignup(c, err)
		return
	}

	pkg.Success(c, 201, tokens)
}

func failSignup(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidTempToken):
		pkg.Fail(c, 401, err.Error())
	case errors.Is(err, service.ErrNameTaken):
		pkg.Fail(c, 409, err.Error())
	default:
		pkg.Fail(c, 500, "가입하지 못했습니다")
	}
}

func (h *authHandler) CheckUsername(c *gin.Context) {
	var req dto.CheckUsernameRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}

	res, err := h.authSvc.IsUsernameAvailable(&req)
	if err != nil {
		pkg.FailInternal(c, err)
		return
	}

	pkg.Success(c, 200, res)
}

func (h *authHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}

	res, err := h.authSvc.Login(&req)
	if err != nil {
		failLogin(c, err)
		return
	}
	pkg.Success(c, 200, res)
}

func (h *authHandler) OauthLogin(c *gin.Context) {
	var req dto.OauthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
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
	switch {
	case errors.As(err, &disabled):
		c.JSON(403, gin.H{"error": gin.H{"message": err.Error(), "reason": disabled.Reason}})
	case errors.Is(err, service.ErrTooManyAttempts):
		pkg.Fail(c, 429, err.Error())
	case errors.Is(err, service.ErrBadCredentials):
		pkg.Fail(c, 401, err.Error())
	default:
		pkg.Fail(c, 401, "로그인하지 못했습니다")
	}
}

func (h *authHandler) Refresh(c *gin.Context) {
	res, err := h.authSvc.Refresh(bearerToken(c))
	if errors.Is(err, service.ErrInvalidSession) {
		pkg.Fail(c, 401, err.Error())
		return
	}
	if err != nil {
		// 401을 주면 웹이 로그아웃으로 처리하므로 일시적인 장애와 구분한다.
		pkg.Fail(c, 500, "로그인 상태를 확인하지 못했습니다")
		return
	}
	pkg.Success(c, 200, res)
}

func (h *authHandler) Logout(c *gin.Context) {
	if err := h.authSvc.Logout(bearerToken(c)); err != nil {
		pkg.Fail(c, 500, "로그아웃하지 못했습니다")
		return
	}
	c.Status(204)
}

func bearerToken(c *gin.Context) string {
	return strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
}
