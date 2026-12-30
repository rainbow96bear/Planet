package model

type Feed struct {
	BaseModel
	ActorID string   `gorm:"type:uuid;not null;index"`
	Actor   User     `gorm:"foreignKey:ActorID"`
	EventID string   `gorm:"type:uuid;not null;index"`
	Event   Event    `gorm:"foreignKey:EventID"`
	Type    FeedType `gorm:"type:varchar(50);not null"`
}

func (Feed) UpdatedAt() {}

type FeedType string

const (
	EventCreated   FeedType = "event.created"
	EventCompleted FeedType = "event.completed"
)
