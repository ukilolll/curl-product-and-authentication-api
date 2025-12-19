package model

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var(
	_ = godotenv.Load()

	username = os.Getenv("DB_USERNAME");
	password = os.Getenv("DB_PASSWORD");
	url = os.Getenv("DB_URL");
	dbName = os.Getenv("DB_NAME")

	db = conn()
	_ = migrate(false)
)

func conn()*gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true",username,password,url,dbName)

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
		  SlowThreshold:              time.Second,   // Slow SQL threshold
		  LogLevel:                   logger.Info, // Log level
		  Colorful:                  true,          // Disable color
		},
	  )
	var err error
	db, err := gorm.Open(mysql.Open(dsn),&gorm.Config{
		Logger : newLogger,
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("db connected")
	return db
}

func migrate(migrate bool)error{
	if(migrate){
		//db.Exec("ALTER TABLE users AUTO_INCREMENT = 1")
		db.AutoMigrate(&User{},&Product{},&Review{},&Order{},&Transition{})
		log.Println("db migreted")
	}
	return nil
}

func IsResultError(result *gorm.DB,text string)error{
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New(text)
	}
	return nil
}

func GetDB() *gorm.DB{
	return db
}

func CreateUser(newUser *User) uint{
	db.Create(newUser)
	var id uint
	db.Raw("SELECT id FROM users ORDER BY id DESC LIMIT 1").Scan(&id)
	return id
}

func CreateProduct(pro *Product){
	db.Create(pro)
}

func GetProductById(id uint,flat string) []Product{
	var products []Product
	var product *Product
	if flat == "user_id"{
		product = &Product{UserID:id}
	}else{
		product = &Product{ID: id}
	}
	
	db.Where(product).Find(&products)
	return products
}

func Update(table string,id interface{},values map[string]interface{}) error{
	result := db.Table(table).Where("id = ?",id).Updates(values)
	return IsResultError(result,"update failed: no rows affected")
}

func Delete(table string ,id interface{}) error{
	result := db.Exec("DELETE FROM products WHERE id = ?",id)
	return IsResultError(result,"delete failed: no rows affected")

}

func CreateOrders(values []*Order) error{
	result := db.Create(values)
	err := IsResultError(result,"create failed")
	return err
}