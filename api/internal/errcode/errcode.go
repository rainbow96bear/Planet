// Package errcode는 사용자에게 보내는 모든 오류를 한곳에 모은다.
//
// 코드는 "영역-번호"다. 번호의 첫 자리로 종류를 알 수 있고, HTTP 상태도 그에 맞춘다.
//
//	1xx 입력을 고치면 됨      400
//	2xx 로그인이나 권한 문제   401, 403
//	3xx 없거나 볼 수 없음      404
//	4xx 겹치거나 제한을 넘음   409, 413, 429
//	9xx 서버 고장. 운영자가 고쳐야 함   500, 503
//
// 한번 쓴 코드는 뜻을 바꾸거나 다른 오류에 다시 쓰지 않는다. 지난 로그를 잘못 읽게 된다.
// 웹에서 나는 오류(WEB-)는 web/src/lib/utils/errorRef.ts에 있다. 설명은 docs/ERRORS.md에 함께 적는다.
package errcode

type Code struct {
	ID      string
	Status  int
	Message string
}

// Error가 있어 서비스가 그대로 오류로 돌려줄 수 있다.
func (c Code) Error() string { return c.Message }

// IsFault는 사용자가 아니라 서버의 문제인지 알려 준다.
func (c Code) IsFault() bool { return c.Status >= 500 }

var (
	// AUTH: 로그인과 가입
	UsernameLength      = Code{"AUTH-101", 400, "아이디는 4~20자여야 합니다"}
	NicknameLength      = Code{"AUTH-102", 400, "닉네임은 2~20자여야 합니다"}
	PasswordLength      = Code{"AUTH-103", 400, "비밀번호는 8~72자여야 합니다"}
	AgreementRequired   = Code{"AUTH-104", 400, "필수 약관에 동의해 주세요"}
	LoginRequired       = Code{"AUTH-201", 401, "인증이 필요합니다"}
	SignupExpired       = Code{"AUTH-202", 401, "로그인 정보가 만료됐습니다"}
	SessionExpired      = Code{"AUTH-203", 401, "로그인이 만료됐습니다"}
	BadCredentials      = Code{"AUTH-204", 401, "아이디 또는 비밀번호가 올바르지 않습니다"}
	AccountDisabled     = Code{"AUTH-205", 403, "이용이 정지된 계정입니다"}
	OAuthRejected       = Code{"AUTH-206", 401, "로그인하지 못했습니다"}
	NameTaken           = Code{"AUTH-401", 409, "이미 사용 중인 아이디 또는 닉네임입니다"}
	TooManyLogins       = Code{"AUTH-402", 429, "로그인 시도가 너무 많습니다. 잠시 후 다시 시도해 주세요"}
	SignupFailed        = Code{"AUTH-901", 500, "가입하지 못했습니다"}
	LoginFailed         = Code{"AUTH-902", 500, "로그인하지 못했습니다"}
	RefreshFailed       = Code{"AUTH-903", 500, "로그인 상태를 확인하지 못했습니다"}
	LogoutFailed        = Code{"AUTH-904", 500, "로그아웃하지 못했습니다"}
	UsernameCheckFailed = Code{"AUTH-905", 500, "아이디를 확인하지 못했습니다"}

	// USER: 프로필과 검색
	ConfirmMismatch     = Code{"USER-101", 400, "아이디가 일치하지 않습니다"}
	NotMyProfile        = Code{"USER-201", 403, "내 프로필만 바꿀 수 있습니다"}
	UserNotFound        = Code{"USER-301", 404, "존재하지 않는 사용자입니다"}
	UserUnavailable     = Code{"USER-302", 404, "지금은 볼 수 없는 프로필입니다"}
	ProfileLoadFailed   = Code{"USER-901", 500, "프로필을 불러오지 못했습니다"}
	ProfileSaveFailed   = Code{"USER-902", 500, "프로필을 저장하지 못했습니다"}
	AccountDeleteFailed = Code{"USER-903", 500, "계정을 삭제하지 못했습니다"}
	SearchFailed        = Code{"USER-904", 500, "검색하지 못했습니다"}

	// IMAGE: 프로필 사진
	ImageRequired     = Code{"IMAGE-101", 400, "사진 파일이 필요합니다"}
	ImageUnreadable   = Code{"IMAGE-102", 400, "이미지 파일을 읽을 수 없습니다"}
	ImageType         = Code{"IMAGE-103", 400, "지원하지 않는 이미지 형식입니다"}
	ImageUploadOff    = Code{"IMAGE-201", 403, "지금은 사진을 올릴 수 없습니다"}
	ImageTooLarge     = Code{"IMAGE-401", 413, "이미지 크기는 5MB 이하여야 합니다"}
	ImageUploadFailed = Code{"IMAGE-901", 500, "사진을 올리지 못했습니다"}
	ImageDeleteFailed = Code{"IMAGE-902", 500, "사진을 지우지 못했습니다"}

	// EVENT: 일정
	RepeatTooLong           = Code{"EVENT-101", 400, "반복은 시작하는 날부터 1년까지 등록할 수 있습니다"}
	RepeatEmpty             = Code{"EVENT-102", 400, "종료일까지 반복할 날이 없습니다"}
	CopyOwnEvent            = Code{"EVENT-103", 400, "내 일정은 추가할 수 없습니다"}
	NotEventOwner           = Code{"EVENT-201", 403, "내 일정만 바꿀 수 있습니다"}
	EventNotFound           = Code{"EVENT-301", 404, "존재하지 않는 일정입니다"}
	EventCreateFailed       = Code{"EVENT-901", 500, "일정을 추가하지 못했습니다"}
	EventLoadFailed         = Code{"EVENT-902", 500, "일정을 불러오지 못했습니다"}
	CalendarLoadFailed      = Code{"EVENT-903", 500, "달력을 불러오지 못했습니다"}
	OrbitCalendarLoadFailed = Code{"EVENT-904", 500, "Orbit 일정을 불러오지 못했습니다"}
	EventUpdateFailed       = Code{"EVENT-905", 500, "일정을 수정하지 못했습니다"}
	EventDeleteFailed       = Code{"EVENT-906", 500, "일정을 삭제하지 못했습니다"}
	EventCompleteFailed     = Code{"EVENT-907", 500, "완료 상태를 바꾸지 못했습니다"}
	EventCopyFailed         = Code{"EVENT-908", 500, "내 일정에 추가하지 못했습니다"}

	// REACT: 반응
	ReactionFailed       = Code{"REACT-901", 500, "반응을 남기지 못했습니다"}
	ReactionRemoveFailed = Code{"REACT-902", 500, "반응을 취소하지 못했습니다"}

	// ORBIT: Orbit 관계
	SelfOrbit            = Code{"ORBIT-101", 400, "자기 자신은 Orbit할 수 없습니다"}
	OrbitRequestNotFound = Code{"ORBIT-301", 404, "대기 중인 요청이 없습니다"}
	UserBlocked          = Code{"ORBIT-401", 409, "차단한 사용자입니다. 먼저 차단을 해제해 주세요"}
	OrbitFailed          = Code{"ORBIT-901", 500, "Orbit하지 못했습니다"}
	OrbitLeaveFailed     = Code{"ORBIT-902", 500, "Orbit을 해제하지 못했습니다"}
	OrbitListFailed      = Code{"ORBIT-903", 500, "목록을 불러오지 못했습니다"}
	OrbitAcceptFailed    = Code{"ORBIT-904", 500, "요청을 수락하지 못했습니다"}
	OrbitRemoveFailed    = Code{"ORBIT-905", 500, "내보내거나 거절하지 못했습니다"}

	// FEED: 탐색
	FeedLoadFailed    = Code{"FEED-901", 500, "피드를 불러오지 못했습니다"}
	ExploreLoadFailed = Code{"FEED-902", 500, "전체 활동을 불러오지 못했습니다"}

	// NOTI: 알림과 푸시
	PushUnsupported        = Code{"NOTI-101", 400, "알림을 켤 수 없는 브라우저입니다"}
	NotiListFailed         = Code{"NOTI-901", 500, "알림을 불러오지 못했습니다"}
	NotiCountFailed        = Code{"NOTI-902", 500, "알림 수를 불러오지 못했습니다"}
	NotiReadFailed         = Code{"NOTI-903", 500, "읽음으로 바꾸지 못했습니다"}
	NotiSettingsLoadFailed = Code{"NOTI-904", 500, "알림 설정을 불러오지 못했습니다"}
	NotiSettingsSaveFailed = Code{"NOTI-905", 500, "알림 설정을 저장하지 못했습니다"}
	PushOnFailed           = Code{"NOTI-906", 500, "알림을 켜지 못했습니다"}
	PushOffFailed          = Code{"NOTI-907", 500, "알림을 끄지 못했습니다"}

	// SAFE: 차단과 신고
	SelfBlock       = Code{"SAFE-101", 400, "자기 자신은 차단할 수 없습니다"}
	SelfReport      = Code{"SAFE-102", 400, "자기 자신은 신고할 수 없습니다"}
	TooManyReports  = Code{"SAFE-401", 429, "오늘 보낼 수 있는 신고를 모두 보냈습니다. 내일 다시 시도해 주세요"}
	BlockFailed     = Code{"SAFE-901", 500, "차단하지 못했습니다"}
	UnblockFailed   = Code{"SAFE-902", 500, "차단을 해제하지 못했습니다"}
	BlockListFailed = Code{"SAFE-903", 500, "차단 목록을 불러오지 못했습니다"}
	ReportFailed    = Code{"SAFE-904", 500, "신고를 보내지 못했습니다"}

	// SYS: API 서버 전체
	BadRequest   = Code{"SYS-101", 400, "요청 내용이 올바르지 않습니다"}
	NoRoute      = Code{"SYS-301", 404, "없는 API입니다"}
	Panic        = Code{"SYS-901", 500, "요청을 처리하지 못했습니다. 잠시 후 다시 시도해 주세요"}
	KeyMismatch  = Code{"SYS-902", 503, "서비스를 이용할 수 없습니다"}
	DatabaseDown = Code{"SYS-903", 503, "데이터베이스에 연결하지 못했습니다"}
)

// All은 겹치는 코드와 문서에서 빠진 코드를 찾는 시험에 쓴다.
var All = []Code{
	UsernameLength, NicknameLength, PasswordLength, AgreementRequired, LoginRequired, SignupExpired, SessionExpired, BadCredentials, AccountDisabled, OAuthRejected, NameTaken, TooManyLogins, SignupFailed, LoginFailed, RefreshFailed, LogoutFailed, UsernameCheckFailed,
	ConfirmMismatch, NotMyProfile, UserNotFound, UserUnavailable, ProfileLoadFailed, ProfileSaveFailed, AccountDeleteFailed, SearchFailed,
	ImageRequired, ImageUnreadable, ImageType, ImageUploadOff, ImageTooLarge, ImageUploadFailed, ImageDeleteFailed,
	RepeatTooLong, RepeatEmpty, CopyOwnEvent, NotEventOwner, EventNotFound, EventCreateFailed, EventLoadFailed, CalendarLoadFailed, OrbitCalendarLoadFailed, EventUpdateFailed, EventDeleteFailed, EventCompleteFailed, EventCopyFailed,
	ReactionFailed, ReactionRemoveFailed,
	SelfOrbit, OrbitRequestNotFound, UserBlocked, OrbitFailed, OrbitLeaveFailed, OrbitListFailed, OrbitAcceptFailed, OrbitRemoveFailed,
	FeedLoadFailed, ExploreLoadFailed,
	PushUnsupported, NotiListFailed, NotiCountFailed, NotiReadFailed, NotiSettingsLoadFailed, NotiSettingsSaveFailed, PushOnFailed, PushOffFailed,
	SelfBlock, SelfReport, TooManyReports, BlockFailed, UnblockFailed, BlockListFailed, ReportFailed,
	BadRequest, NoRoute, Panic, KeyMismatch, DatabaseDown,
}
