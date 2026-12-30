package storage

import (
	"bytes"
	"errors"
	"io"
	"net/http"
)

// MaxProfileImageSize는 프로필 이미지 한 장의 최대 크기다.
const MaxProfileImageSize = 5 << 20 // 5MB

var (
	ErrImageTooLarge        = errors.New("이미지 크기는 5MB 이하여야 합니다")
	ErrUnsupportedImageType = errors.New("지원하지 않는 이미지 형식입니다")
)

var imageExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

// Image는 크기와 형식 검사를 통과한 이미지다.
type Image struct {
	Data        []byte
	ContentType string
	Ext         string
}

func (i *Image) Reader() io.Reader { return bytes.NewReader(i.Data) }

// ReadImage는 이미지를 읽으면서 크기와 형식을 검사한다.
// 클라이언트가 보낸 Content-Type과 파일명은 조작할 수 있으므로 실제 바이트로만 판별한다.
func ReadImage(r io.Reader) (*Image, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxProfileImageSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxProfileImageSize {
		return nil, ErrImageTooLarge
	}
	contentType := http.DetectContentType(data)
	ext, ok := imageExtensions[contentType]
	if !ok {
		return nil, ErrUnsupportedImageType
	}
	return &Image{Data: data, ContentType: contentType, Ext: ext}, nil
}
