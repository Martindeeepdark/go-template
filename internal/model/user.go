package model

type User struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	Username  string `gorm:"column:username"`
	Nickname  string `gorm:"column:nickname"`
	Email     string `gorm:"column:email"`
	Phone     string `gorm:"column:phone"`
	Avatar    string `gorm:"column:avatar"`
	Status    int32  `gorm:"column:status"`
	CreatedAt int64  `gorm:"column:created_at"`
	UpdatedAt int64  `gorm:"column:updated_at"`
}

func (User) TableName() string { return "user" }
