package main

import (
	"fmt"
	con "github/ukilolll/market/controller"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var(
	_ = godotenv.Load()
)


func main() {
	runTest := false
	if(runTest){
		Test()
		return;
	}

	router :=gin.Default()
	router.GET("/home",con.CheckLogin,func(ctx *gin.Context) {
		email, ex1 := ctx.Get("email")
		name,ex2 := ctx.Get("name")
		id,ex3 := ctx.Get("id")
		if !ex1 || !ex2 || !ex3{
			ctx.String(500, "Unable to retrieve user email")
			return
		}
		ctx.String(200, fmt.Sprintf("Welcome to dashboard%v, %v! user %v ", id,name,email))
	})
	router.GET("image/:name",con.ProductImage)

	//http://localhost:3000/auth/google/logout
	auth := router.Group("auth")
	auth.GET("/google/logout",con.GoogleLogout)
	auth.GET("/google/callback",con.GoogleCallback)
	auth.GET("/google/login",con.GoogleLogin)

	product := router.Group("product")
	product.GET("",con.GetProduct)
	product.POST("create",con.CheckLogin,con.CreateProduct)
	product.POST("update",con.CheckLogin,con.Update("products"))
	product.POST("delete",con.CheckLogin,con.Delete("products"))

	router.POST("transition",con.CheckLogin,con.MakeTransition())

	router.Run(fmt.Sprint(":%v",os.Getenv("PORT")))
}