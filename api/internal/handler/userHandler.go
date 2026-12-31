package handler

import (
	"errors"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler interface {
	GetProfile(c *gin.Context)
	GetMe(c *gin.Context)
	DeleteAccount(c *gin.Context)
	UpdateProfile(c *gin.Context)
	UploadProfileImage(c *gin.Context)
	DeleteProfileImage(c *gin.Context)
}

type userHandler struct {
	userSvc     service.UserService
	imageUpload bool
}

func NewUserHandler(userSvc service.UserService, imageUpload bool) UserHandler {
	return &userHandler{userSvc: userSvc, imageUpload: imageUpload}
}

func (h *userHandler) GetProfile(c *gin.Context) {
	req := dto.GetProfileRequest{
		Username:        c.Param("username"),
		RequesterUserId: c.GetString("userID"),
	}
	profile, err := h.userSvc.GetProfile(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.ProfileLoadFailed)
		return
	}

	pkg.Success(c, 200, profile)
}

func (h *userHandler) GetMe(c *gin.Context) {
	profile, err := h.userSvc.GetMe(c.Request.Context(), c.GetString("userID"))
	if errors.Is(err, errcode.UserNotFound) {
		pkg.Fail(c, errcode.LoginRequired) // 탈퇴한 계정의 남은 토큰
		return
	}
	if err != nil {
		pkg.FailErr(c, err, errcode.ProfileLoadFailed)
		return
	}
	pkg.Success(c, 200, profile)
}

func (h *userHandler) DeleteAccount(c *gin.Context) {
	var req dto.DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}
	err := h.userSvc.DeleteAccount(c.Request.Context(), c.GetString("userID"), req.Username)
	if err != nil {
		pkg.FailErr(c, err, errcode.AccountDeleteFailed)
		return
	}
	c.Status(204)
}

func (h *userHandler) UpdateProfile(c *gin.Context) {
	userid := c.Param("userid")
	requesterID := c.GetString("userID")

	if userid != requesterID {
		pkg.Fail(c, errcode.NotMyProfile)
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}
	req.UserID = userid

	result, err := h.userSvc.UpdateProfile(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.ProfileSaveFailed)
		return
	}
	pkg.Success(c, 200, result)
}

func (h *userHandler) UploadProfileImage(c *gin.Context) {
	userid := c.Param("userid")
	requesterID := c.GetString("userID")

	if userid != requesterID {
		pkg.Fail(c, errcode.NotMyProfile)
		return
	}

	if !parseProfileForm(c) {
		return
	}
	image, ok := readProfileImage(c, h.imageUpload)
	if !ok {
		return
	}
	if image == nil {
		pkg.Fail(c, errcode.ImageRequired)
		return
	}

	req := dto.UploadProfileImageRequest{
		UserID: userid,
		Image:  image,
	}

	result, err := h.userSvc.UploadProfileImage(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.ImageUploadFailed)
		return
	}

	pkg.Success(c, 200, result)
}

func (h *userHandler) DeleteProfileImage(c *gin.Context) {
	userid := c.Param("userid")
	requesterID := c.GetString("userID")

	if userid != requesterID {
		pkg.Fail(c, errcode.NotMyProfile)
		return
	}

	if err := h.userSvc.DeleteProfileImage(c.Request.Context(), userid); err != nil {
		pkg.FailErr(c, err, errcode.ImageDeleteFailed)
		return
	}

	pkg.Success(c, 200, nil)
}
