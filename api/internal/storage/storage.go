package storage

import (
	"fmt"
	"io"
	"time"
)

// UploadInput은 파일 저장에 필요한 데이터를 담는다.
type UploadInput struct {
	Key         string
	Reader      io.Reader
	ContentType string
	Size        int64
}

// FileStorage는 파일 저장소에 대한 추상화다.
// 로컬 디스크, Supabase Storage, Cloudflare R2, GCS 등
// 어떤 구현체로 교체되든 이 인터페이스만 만족하면 서비스 레이어 코드는 변경되지 않는다.
type FileStorage interface {
	// Upload는 파일을 저장하고 접근 가능한 URL을 반환한다.
	Upload(input UploadInput) (string, error)
	// Delete는 저장된 파일을 삭제한다. url은 Upload가 반환한 값이다.
	Delete(url string) error
}

// ProfileImageKey는 유저 프로필 이미지의 저장 경로(Key)를 만든다.
// 형식: profile-images/{userID}/{unix nano timestamp}{ext}
// 원본 파일명은 쓰지 않는다. ext는 ReadImage가 실제 바이트로 판별한 값이어야 한다.
// 타임스탬프를 붙이는 이유는 재업로드했을 때 캐시가 깨지도록 하기 위함이다.
func ProfileImageKey(userID, ext string) string {
	return fmt.Sprintf("profile-images/%s/%d%s", userID, time.Now().UnixNano(), ext)
}
