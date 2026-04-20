package service

import (
	"context"
	"fmt"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/common/limiter"
	"github.com/QuantumNous/new-api/setting"
)

const channelRPMKeyPrefix = "channel_rpm:"

// IsChannelAvailable returns true if the channel passes both rate and concurrency checks.
// On Redis errors it fails open (returns true) to avoid blocking requests.
func IsChannelAvailable(channelID int, rateLimitRPM int, maxConcurrent int) bool {
	// Rate limit check
	if rateLimitRPM > 0 && common.RedisEnabled {
		rdb := common.RDB
		if rdb != nil {
			ctx := context.Background()
			tb := limiter.New(ctx, rdb)
			key := fmt.Sprintf("%s%d", channelRPMKeyPrefix, channelID)
			// rate (tokens/sec) = rpm/60, capacity = rpm*2 to allow short bursts
			rate := int64(rateLimitRPM) / 60
			if rate < 1 {
				rate = 1
			}
			capacity := int64(rateLimitRPM) * 2
			allowed, err := tb.Allow(ctx, key,
				limiter.WithCapacity(capacity),
				limiter.WithRate(rate),
				limiter.WithRequested(1),
			)
			if err != nil {
				common.SysLog(fmt.Sprintf("channel rate limiter check error for channel %d: %v (fail-open)", channelID, err))
			} else if !allowed {
				return false
			}
		}
	}

	// Concurrency check
	if maxConcurrent > 0 {
		idleTimeout := setting.SessionIdleTimeoutSeconds
		count, err := common.GetChannelActiveSessionCount(channelID, idleTimeout)
		if err != nil {
			common.SysLog(fmt.Sprintf("channel concurrency check error for channel %d: %v (fail-open)", channelID, err))
			return true
		}
		if count >= int64(maxConcurrent) {
			return false
		}
	}

	return true
}
