package entity

type User struct {
	ID             int64
	Username       string
	Nickname       string
	Email          Email
	Phone          Phone
	Avatar         string
	Status         int32
	HashedPassword string
	CreatedAt      int64
	UpdatedAt      int64
}

type Email string

func (e Email) IsValid() bool {
	if len(e) == 0 {
		return false
	}
	for i := 0; i < len(e); i++ {
		if e[i] == '@' {
			return true
		}
	}
	return false
}

type Phone string

func (p Phone) IsValid() bool {
	return len(p) == 11
}

func (p Phone) String() string {
	return string(p)
}
