package dto

type NotificationSettingsResponse struct {
	Orbit    bool `json:"orbit"`
	Reaction bool `json:"reaction"`
	Reminder bool `json:"reminder"`
	// 브라우저가 구독할 때 쓰는 공개키. 서버에 푸시를 설정하지 않았으면 빈 문자열이다.
	PushPublicKey string `json:"push_public_key"`
}

// 보낸 항목만 바꾼다.
type UpdateNotificationSettingsRequest struct {
	Orbit    *bool `json:"orbit"`
	Reaction *bool `json:"reaction"`
	Reminder *bool `json:"reminder"`
}

// 브라우저의 PushSubscription.toJSON() 형태
type SavePushSubscriptionRequest struct {
	Endpoint string `json:"endpoint" binding:"required,max=1000"`
	Keys     struct {
		P256dh string `json:"p256dh" binding:"required,max=100"`
		Auth   string `json:"auth" binding:"required,max=50"`
	} `json:"keys"`
}

type DeletePushSubscriptionRequest struct {
	Endpoint string `json:"endpoint" binding:"required"`
}
