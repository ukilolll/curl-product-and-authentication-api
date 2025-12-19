package controller

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	md "github/ukilolll/market/model"
	un "github/ukilolll/market/unit"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var(
	_ = godotenv.Load()
)

type CreateProductBody struct{
	Name string `form:"name" binding:"required"`
	Description string  `form:"description"`
	Price       float64  `form:"price" binding:"required"`
	Image string  `form:"image"`
}

func isNotImageFile(format string) bool {
	validFormats := map[string]bool{"JPEG": true, "JPG": true, "PNG": true, "GIF": true}
	_, isValid := validFormats[format]
	return  !isValid
}

func CreateProduct(ctx *gin.Context) {
	var body CreateProductBody
	err := ctx.ShouldBind(&body) // bindตาม contendtype
	if un.BadRequestErr.IsErr(err,"",ctx){return}

	file , err := ctx.FormFile("image")
	if un.BadRequestErr.IsErr(err,"there is no file",ctx){return}

	fileName := strings.Split(file.Filename,".")
	fileFormat := strings.ToUpper(fileName[len(fileName) -1])
	if isNotImageFile(fileFormat){
		un.BadRequestErr.SendErr("invalid file format",ctx)
		return
	}

	newFileName :=  strconv.FormatInt(time.Now().UTC().UnixNano(), 10) + "." +fileFormat
	dst :=  os.Getenv("FILE_DB")+ newFileName
	err = ctx.SaveUploadedFile(file,dst)
	if un.InternalErr.IsErr(err,"can't upload file",ctx){return}

	userID,_ := ctx.Get("id") 

	md.CreateProduct(&md.Product{
		UserID: userID.(uint),
		ProductName: body.Name,
		Image:      newFileName,
		Price:       body.Price,
		Description: body.Description,
	})
	ctx.String(200,"create success")
}

func ProductImage(ctx *gin.Context){
	name := ctx.Param("name")
	dst := os.Getenv("FILE_DB") + name
	ctx.File(dst)
}

func GetProduct(ctx *gin.Context)  {
	var querys = []string{"user_id","id"}
	var queryMod string
	var idStr string
	invalid := true
	for _, q := range querys {
		id := ctx.Query(q)
		if id != ""{
			idStr = id
			invalid = false
			queryMod = q
			break
		}
	}
	if invalid{
		un.NotFoundErr.SendErr("query not found",ctx)
		return
	}
	
	userid,err := strconv.ParseUint(idStr,10,64)
	if un.NotFoundErr.IsErr(err,"",ctx) {return}

	product := md.GetProductById(uint(userid),queryMod)
	if len(product) == 0{
		msg := fmt.Sprintf("%s %s not found",queryMod,idStr)
		un.NotFoundErr.SendErr(msg,ctx)
		return
	}
	ctx.JSON(200,product)
}
// smart ass :)
func Update(table string) gin.HandlerFunc{
return func (ctx *gin.Context)  {
	var body map[string]interface{}
	ctx.BindJSON(&body)
	id , ok := body["id"] 
	if !ok{
		un.BadRequestErr.SendErr("id column is missing!",ctx)
		return
	}
	delete(body,"id")

	err := md.Update(table,id,body)
	if un.BadRequestErr.IsErr(err,err.Error(),ctx){return}

	ctx.String(200,"update success")
}	
}

func Delete(table string) gin.HandlerFunc{
return func (ctx *gin.Context)  {
	var body map[string]interface{}
	ctx.BindJSON(&body)
	id , ok := body["id"] 
	if !ok{
		un.BadRequestErr.SendErr("id column is missing!",ctx)
		return
	}

	err := md.Delete(table,id)
	if un.BadRequestErr.IsErr(err,err.Error(),ctx){return}

	ctx.String(200,"delete success")
}
}

