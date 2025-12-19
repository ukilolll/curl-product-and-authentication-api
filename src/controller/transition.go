package controller

import (
	un "github/ukilolll/market/unit"
	md "github/ukilolll/market/model"
	
	"github.com/gin-gonic/gin"
)



type OrderBody struct {
	ProductID uint `json:"product_id" binding:"required"`
	Amount    uint `json:"amount" binding:"required"`
}
type MakeTransitionBody struct {
	PaymentMethod string      `json:"payment_method" binding:"required"`
	Orders        []OrderBody `json:"orders" binding:"required"`
}

func MakeTransition() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var body MakeTransitionBody
		err := ctx.BindJSON(&body)
		if un.BadRequestErr.IsErr(err, "", ctx) {
			return
		}

		var ProductId []uint
		for _, v := range body.Orders {
			ProductId = append(ProductId, v.ProductID)
		}

		var Prices []int
		db := md.GetDB()
		result := db.Raw("SELECT price FROM products WHERE id IN ?", ProductId).Scan(&Prices)
		if un.BadRequestErr.IsErr(md.IsResultError(result, ""), "not found product  id", ctx) {
			return
		}

		totalAmount := 0
		for i, v := range body.Orders {
			totalAmount += (Prices[i] * int(v.Amount))
		}

		transition := md.Transition{
			Amount:        totalAmount,
			PaymentMethod: body.PaymentMethod,
		}
		if err := db.Create(&transition).Error; err != nil {
			ctx.JSON(500, gin.H{"error": "Failed to create transition"})
			return
		}
		var transitionId uint
		result = db.Raw("SELECT id FROM transitions order by id DESC LIMIT 1").Scan(&transitionId)
		if un.InternalErr.IsErr(md.IsResultError(result, ""), "", ctx) {
			return
		}

		var orders []*md.Order
		id, _ := ctx.Get("id")
		for _, v := range body.Orders {
			orders = append(orders, &md.Order{
				CustomerID:   id.(uint),
				ProductID:    v.ProductID,
				TransitionID: transitionId,
				TotalAmount:  v.Amount,
			})
		}
		md.CreateOrders(orders)

		ctx.String(200, "Transition success")
	}
}