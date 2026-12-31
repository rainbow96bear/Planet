package dto

// ClientErrorRequest는 브라우저에서 난 오류. 주소에는 아이디가 들어갈 수 있어 page는 묶인 경로(/@[username])로 받는다.
type ClientErrorRequest struct {
	Code      string `json:"code" binding:"required,oneof=WEB-901 WEB-904"`
	RequestID string `json:"request_id" binding:"required"`
	Message   string `json:"message" binding:"required,max=500"`
	Stack     string `json:"stack" binding:"max=4000"`
	Page      string `json:"page" binding:"max=200"`
	Version   string `json:"version" binding:"max=50"`
	Browser   string `json:"browser" binding:"max=300"`
}
