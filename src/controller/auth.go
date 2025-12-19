package controller

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	md "github/ukilolll/market/model"
	un "github/ukilolll/market/unit"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var (
	//constructor
	_ = godotenv.Load()
	//private adtribrute
	oauthConfig = &oauth2.Config{
		RedirectURL:  "http://localhost:3000/auth/google/callback",
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		Endpoint:     google.Endpoint,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
	}
	//make cookie for only url localhost:3000 to use
	store = sessions.NewCookieStore([]byte(os.Getenv("COOKIE_SECRET_KEY")))
)

func CheckLogin(ctx *gin.Context) {
	session, _ := store.Get(ctx.Request, "auth-session")
	id, ok := session.Values["id"]
	if ok {
		ctx.Set("id",id.(uint))
		ctx.Set("email", session.Values["email"])
		ctx.Set("name", session.Values["name"])
		ctx.Next()
	} else {
		ctx.Redirect(http.StatusTemporaryRedirect, "/auth/google/login")
		ctx.String(http.StatusForbidden,"don't login yet")
		ctx.Abort()
	}
}

func GoogleLogout(ctx *gin.Context) {
	//get user cookie
	session, _ := store.Get(ctx.Request, "auth-session")
	//delete it all information
	delete(session.Values, "name")
	delete(session.Values, "email")
	delete(session.Values, "id")
	//create or save user cookie
	session.Save(ctx.Request, ctx.Writer)
	ctx.String(http.StatusOK, "Logged out!")
}

// redirect to if user login http://localhost:3000/auth/google/callback
func GoogleLogin(ctx *gin.Context) {
	url := oauthConfig.AuthCodeURL("random-state")
	ctx.Redirect(http.StatusTemporaryRedirect, url)
}

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
func GoogleCallback(ctx *gin.Context) {
	session, _ := store.Get(ctx.Request, "auth-session")

	if ctx.Query("state") != "random-state" {
		un.BadRequestErr.SendErr("State mismatch", ctx)
	}

	token, err := oauthConfig.Exchange(context.Background(), ctx.Query("code"))
	if un.InternalErr.IsErr(err, "Code exchange failed", ctx) {
		return
	}

	client := oauthConfig.Client(context.Background(), token)
	reponse, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if un.InternalErr.IsErr(err, "Failed to get user info", ctx) {
		return
	}
	//add data to user by oauth reponse
	var user User
	err = json.NewDecoder(reponse.Body).Decode(&user)
	if un.InternalErr.IsErr(err, "Failed to decode user information", ctx) {
		return
	}
	newUser := md.User{
		Email: user.Email,
		Name: user.Name,
	}
	//make cookie that by unique User information
	session.Values["name"] = user.Name
	session.Values["email"] = user.Email
	session.Values["id"] = md.CreateUser(&newUser)
	session.Save(ctx.Request, ctx.Writer)
	
	log.Println(user.Email+ " login")
	ctx.Redirect(http.StatusTemporaryRedirect, "/home")
}
