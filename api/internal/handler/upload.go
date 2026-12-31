package handler

import (
	"errors"
	"net/http"
	"planet/internal/pkg"
	"planet/internal/storage"

	"github.com/gin-gonic/gin"
)

// 이미지 외의 폼 필드와 multipart 헤더가 들어갈 여유분을 더한다.
const maxProfileFormSize = storage.MaxProfileImageSize + 1<<20

// parseProfileForm은 본문 크기를 제한한 채 multipart 폼을 파싱한다.
// c.PostForm은 파싱 오류를 무시하므로, 폼 필드를 읽기 전에 먼저 호출해야 한다.
// 실패하면 응답을 쓰고 false를 반환한다.
func parseProfileForm(c *gin.Context) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxProfileFormSize)
	if _, err := c.MultipartForm(); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			pkg.Fail(c, http.StatusRequestEntityTooLarge, storage.ErrImageTooLarge.Error())
			return false
		}
		pkg.Fail(c, http.StatusBadRequest, "잘못된 요청 형식입니다")
		return false
	}
	return true
}

// readProfileImage는 profile_image 파일을 검사해 반환한다. 파일이 없으면 (nil, true)다.
// 업로드를 꺼 두었는데 파일이 있거나, 검사에 실패하면 응답을 쓰고 false를 반환한다.
func readProfileImage(c *gin.Context, enabled bool) (*storage.Image, bool) {
	fileHeader, err := c.FormFile("profile_image")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, true
	}
	if !enabled {
		pkg.Fail(c, http.StatusForbidden, "지금은 사진을 올릴 수 없습니다")
		return nil, false
	}
	if err != nil {
		pkg.Fail(c, http.StatusBadRequest, "이미지 파일을 읽을 수 없습니다")
		return nil, false
	}

	file, err := fileHeader.Open()
	if err != nil {
		pkg.Fail(c, http.StatusBadRequest, "이미지 파일을 읽을 수 없습니다")
		return nil, false
	}
	defer file.Close()

	image, err := storage.ReadImage(file)
	switch {
	case errors.Is(err, storage.ErrImageTooLarge):
		pkg.Fail(c, http.StatusRequestEntityTooLarge, err.Error())
		return nil, false
	case errors.Is(err, storage.ErrUnsupportedImageType):
		pkg.Fail(c, http.StatusBadRequest, err.Error())
		return nil, false
	case err != nil:
		pkg.Fail(c, http.StatusBadRequest, "이미지 파일을 읽을 수 없습니다")
		return nil, false
	}
	return image, true
}
