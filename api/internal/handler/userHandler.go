package handler

import (
	"errors"
	"planet/internal/dto"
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
	userSvc service.UserService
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
	profile, err := h.userSvc.GetProfile(&req)
	if errors.Is(err, service.ErrUserNotFound) || errors.Is(err, service.ErrUserUnavailable) {
		pkg.Fail(c, 404, err.Error())
		return
	}
	if err != nil {
		pkg.Fail(c, 500, "프로필을 불러오지 못했습니다")
		return
	}

	pkg.Success(c, 200, profile)
}

func (h *userHandler) GetMe(c *gin.Context) {
	profile, err := h.userSvc.GetMe(c.GetString("userID"))
	if errors.Is(err, service.ErrUserNotFound) {
		pkg.Fail(c, 401, "인증이 필요합니다") // 탈퇴한 계정의 남은 토큰
		return
	}
	if err != nil {
		pkg.Fail(c, 500, "프로필을 불러오지 못했습니다")
		return
	}
	pkg.Success(c, 200, profile)
}

func (h *userHandler) DeleteAccount(c *gin.Context) {
	var req dto.DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}
	err := h.userSvc.DeleteAccount(c.GetString("userID"), req.Username)
	if errors.Is(err, service.ErrConfirmMismatch) {
		pkg.Fail(c, 400, err.Error())
		return
	}
	if err != nil {
		pkg.Fail(c, 500, "계정을 삭제하지 못했습니다")
		return
	}
	c.Status(204)
}

func (h *userHandler) UpdateProfile(c *gin.Context) {
	userid := c.Param("userid")
	requesterID := c.GetString("userID")

	if userid != requesterID {
		pkg.Fail(c, 403, "권한이 없습니다")
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}
	req.UserID = userid

	result, err := h.userSvc.UpdateProfile(&req)
	if errors.Is(err, service.ErrNameTaken) {
		pkg.Fail(c, 409, err.Error())
		return
	}
	if err != nil {
		pkg.Fail(c, 500, "프로필을 저장하지 못했습니다")
		return
	}
	pkg.Success(c, 200, result)
}

func (h *userHandler) UploadProfileImage(c *gin.Context) {
	userid := c.Param("userid")
	requesterID := c.GetString("userID")

	if userid != requesterID {
		pkg.Fail(c, 403, "권한이 없습니다")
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
		pkg.Fail(c, 400, "profile_image 파일이 필요합니다")
		return
	}

	req := dto.UploadProfileImageRequest{
		UserID: userid,
		Image:  image,
	}

	result, err := h.userSvc.UploadProfileImage(&req)
	if err != nil {
		pkg.Fail(c, 500, "이미지 업로드에 실패했습니다")
		return
	}

	pkg.Success(c, 200, result)
}

func (h *userHandler) DeleteProfileImage(c *gin.Context) {
	userid := c.Param("userid")
	requesterID := c.GetString("userID")

	if userid != requesterID {
		pkg.Fail(c, 403, "권한이 없습니다")
		return
	}

	if err := h.userSvc.DeleteProfileImage(userid); err != nil {
		pkg.Fail(c, 500, "이미지 삭제에 실패했습니다")
		return
	}

	pkg.Success(c, 200, nil)
}
