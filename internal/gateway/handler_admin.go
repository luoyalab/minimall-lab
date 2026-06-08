package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"minimall-lab/internal/orchestration"
)

func (h *Handler) publishProduct(c *gin.Context) {
	var body struct {
		ProductID       string `json:"productID"`
		Name            string `json:"name"`
		Price           int64  `json:"price"`
		Quantity        int32  `json:"quantity"`
		EnableFlash     bool   `json:"enableFlash"`
		FlashTitle      string `json:"flashTitle"`
		FlashPriceCents int64  `json:"flashPriceCents"`
		TotalQuota      int32  `json:"totalQuota"`
		LimitPerUser    int32  `json:"limitPerUser"`
		StartUnix       int64  `json:"startUnix"`
		DurationSec     int64  `json:"durationSec"`
	}
	if !bindJSON(c, &body) {
		return
	}
	orch := newPublishProductOrchestrator(h.clients)
	result, err := orch.Run(c.Request.Context(), orchestration.PublishProductRequest{
		ProductID: body.ProductID, Name: body.Name, Price: body.Price, Quantity: body.Quantity,
		EnableFlash: body.EnableFlash, FlashTitle: body.FlashTitle, FlashPriceCents: body.FlashPriceCents,
		TotalQuota: body.TotalQuota, LimitPerUser: body.LimitPerUser,
		StartUnix: body.StartUnix, DurationSec: body.DurationSec,
	})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"productID": result.ProductID, "name": result.Name, "price": result.Price,
		"quantity": result.Quantity, "flashEnabled": result.FlashEnabled,
		"activityID": result.ActivityID, "flashTitle": result.FlashTitle, "flashStatus": result.FlashStatus,
		"flashStartUnix": result.FlashStartUnix, "flashEndUnix": result.FlashEndUnix,
	})
}
