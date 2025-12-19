package model


import(
	"time"
)

type User struct{
	ID uint `gorm:"primaryKey;autoIncrement"`
	Email string `gorm:"unique;not null"`
	Name string  `gorm:"not null"`
	CreateAt time.Time `gorm:"autoCreateTime"`
}

type Product struct{
	ID uint
	UserID uint `gorm:"foreignKey:UserID"`
	ProductName string `gorm:"not null"`
	Image string  `gorm:"not null"`
	Price       float64 `gorm:"not null"`
	Description string
	CreatedAt   time.Time  `gorm:"autoCreateTime"`
}

type Review struct{
	ID uint
	UserID uint `gorm:"not null"`
	ProductID uint `gorm:"not null"`
	Star uint `gorm:"not null"`
	Comment    string 
	CreateAt time.Time `gorm:"autoCreateTime"`
	User User `gorm:"foreignKey:UserID"`
	Product Product `gorm:"foreignKey:ProductID"`
}

type Order struct{
	ID uint 
	CustomerID  uint `gorm:"foreignKey:customerID"`
	ProductID uint `gorm:"not null"`
	TransitionID uint `gorm:"not null"`
	TotalAmount uint `gorm:"not null"`
	CreateAt time.Time `gorm:"autoCreateTime"`
	Transition Transition `gorm:"foreignKey:TransitionID"`
}

type Transition struct{
	ID uint
	Amount int `gorm:"not null"`
	PaymentMethod string `gorm:"size:50;not null"`
	CreateAt time.Time `gorm:"autoCreateTime"`
}

