package unit

import (
	"errors"
	"fmt"
	"log"
	"github.com/gin-gonic/gin"
)


type ApiError struct {
	appErr error
	status int
}


var(
	InternalErr = ApiError{errors.New("internal fails"),500}
	BadRequestErr = ApiError{errors.New("bad request"),400} 
	NotFoundErr = ApiError{ errors.New("404 not found"),404} 
)

func (api *ApiError)SendErr(addON string,ctx *gin.Context){
	msg := api.appErr.Error()
	if addON != ""{
		msg = fmt.Sprintf("%v(%v)",msg,addON)
	}
	ctx.JSON(api.status,gin.H{"msg":msg})
}

func (api *ApiError)IsErr(sevErr error ,addON string,ctx *gin.Context) bool{
	if sevErr == nil {
		return false
	}
	log.Println(sevErr.Error())

	msg := api.appErr.Error()
	if addON != ""{
		msg = fmt.Sprintf("%v(%v)",msg,addON)
	}
	ctx.JSON(api.status,gin.H{"msg":msg})
	return true
}