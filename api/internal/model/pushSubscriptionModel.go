package model

// PushSubscription은 푸시 알림을 켠 브라우저 하나다. 한 사람이 여러 기기를 쓸 수 있다.
type PushSubscription struct {
	BaseModel
	UserID   string `gorm:"type:uuid;not null;index"`
	Endpoint string `gorm:"type:varchar(1000);not null;uniqueIndex"`
	P256dh   string `gorm:"type:varchar(100);not null"`
	Auth     string `gorm:"type:varchar(50);not null"`
}
