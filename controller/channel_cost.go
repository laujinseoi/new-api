package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

func GetChannelCostAnalysis(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	if days <= 0 || days > 90 {
		days = 7
	}

	startTime := time.Now().AddDate(0, 0, -days).Unix()

	type ChannelCost struct {
		ChannelId    int    `json:"channel_id"`
		ChannelName  string `json:"channel_name"`
		BillingType  int    `json:"billing_type"`
		TotalQuota   int64  `json:"total_quota"`
		RequestCount int64  `json:"request_count"`
		AvgQuota     int64  `json:"avg_quota"`
	}

	type rawResult struct {
		ChannelId    int   `json:"channel_id"`
		TotalQuota   int64 `json:"total_quota"`
		RequestCount int64 `json:"request_count"`
	}

	var results []rawResult
	err := model.LOG_DB.Model(&model.Log{}).
		Select("channel_id, SUM(quota) as total_quota, COUNT(*) as request_count").
		Where("type = ? AND created_at >= ?", model.LogTypeConsume, startTime).
		Group("channel_id").
		Having("channel_id > 0").
		Find(&results).Error

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	var costData []ChannelCost
	for _, r := range results {
		ch, chErr := model.CacheGetChannel(r.ChannelId)
		name := ""
		billingType := 0
		if chErr == nil && ch != nil {
			name = ch.Name
			if ch.BillingType != nil {
				billingType = *ch.BillingType
			}
		}
		avgQuota := int64(0)
		if r.RequestCount > 0 {
			avgQuota = r.TotalQuota / r.RequestCount
		}
		costData = append(costData, ChannelCost{
			ChannelId:    r.ChannelId,
			ChannelName:  name,
			BillingType:  billingType,
			TotalQuota:   r.TotalQuota,
			RequestCount: r.RequestCount,
			AvgQuota:     avgQuota,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    costData,
	})
}
