package handler

import (
	"planet/internal/dto"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler interface {
	GetProfile(c *gin.Context)
	GetMe(c *gin.Context)
	UpdateProfile(c *gin.Context)
	UploadProfileImage(c *gin.Context)
	DeleteProfileImage(c *gin.Context)
}

type userHandler struct {
	userSvc service.UserService
}

func NewUserHandler(userSvc service.UserService) UserHandler {
	return &userHandler{
		userSvc: userSvc,
	}
}

func (h *userHandler) GetProfile(c *gin.Context) {
	userID := c.Param("userid")

	req := dto.GetProfileRequest{
		UserId:          userID,
		RequesterUserId: c.GetString("userID"),
	}
	profile, err := h.userSvc.GetProfile(&req)
	if err != nil {
		pkg.Fail(c, 500, err.Error())
		return
	}

	pkg.Success(c, 200, profile)
}

func (h *userHandler) GetMe(c *gin.Context) {
	requesterID := c.GetString("userID")
	if requesterID == "" {
		pkg.Fail(c, 401, "인증이 필요합니다")
		return
	}

	req := dto.GetProfileRequest{
		UserId:          requesterID,
		RequesterUserId: requesterID,
	}
	profile, err := h.userSvc.GetProfile(&req)
	if err != nil {
		pkg.Fail(c, 500, err.Error())
		return
	}

	pkg.Success(c, 200, profile)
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
	if err != nil {
		pkg.Fail(c, 500, err.Error())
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
	image, ok := readProfileImage(c)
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
