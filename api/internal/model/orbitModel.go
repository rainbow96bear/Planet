package model

// Orbit은 Orbiter가 Orbited의 일정을 따라가는 관계다.
// Pending은 아직 수락되지 않은 요청이므로, 일정 공개나 인원수에는 Accepted만 반영해야 한다.
type Orbit struct {
	BaseModel
	OrbiterID string      `gorm:"type:uuid;uniqueIndex:idx_orbiter_orbited"`
	OrbitedID string      `gorm:"type:uuid;uniqueIndex:idx_orbiter_orbited;index"`
	Status    OrbitStatus `gorm:"type:varchar(20);not null;default:pending"`
}

type OrbitStatus string

const (
	OrbitStatusNone     OrbitStatus = "none" // 관계 없음. DB에는 저장하지 않는다.
	OrbitStatusPending  OrbitStatus = "pending"
	OrbitStatusAccepted OrbitStatus = "accepted"
)
