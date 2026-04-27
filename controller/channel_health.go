package controller

import (
	"net/http"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func GetChannelHealth(c *gin.Context) {
	tracker := service.GetHealthTracker()
	summaries := tracker.GetAllHealthSummaries()

	type ChannelHealthResponse struct {
		service.ChannelHealthSummary
		ChannelName string `json:"channel_name"`
		BillingType int    `json:"billing_type"`
	}

	var result []ChannelHealthResponse
	for _, s := range summaries {
		ch, err := model.CacheGetChannel(s.ChannelID)
		name := ""
		billingType := 0
		if err == nil && ch != nil {
			name = ch.Name
			if ch.BillingType != nil {
				billingType = *ch.BillingType
			}
		}
		result = append(result, ChannelHealthResponse{
			ChannelHealthSummary: s,
			ChannelName:          name,
			BillingType:          billingType,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}
