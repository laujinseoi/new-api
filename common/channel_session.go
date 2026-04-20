package common

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

const channelSessionsKeyPrefix = "channel_sessions:"

func channelSessionsKey(channelID int) string {
	return fmt.Sprintf("%s%d", channelSessionsKeyPrefix, channelID)
}

// AddChannelSession records a session as active on a channel (ZADD score=now).
func AddChannelSession(channelID int, sessionID string) error {
	if !RedisEnabled {
		return nil
	}
	ctx := context.Background()
	score := float64(time.Now().Unix())
	return RDB.ZAdd(ctx, channelSessionsKey(channelID), &redis.Z{Score: score, Member: sessionID}).Err()
}

// RefreshChannelSession updates the last-seen timestamp (sliding TTL).
func RefreshChannelSession(channelID int, sessionID string) error {
	if !RedisEnabled {
		return nil
	}
	ctx := context.Background()
	score := float64(time.Now().Unix())
	return RDB.ZAdd(ctx, channelSessionsKey(channelID), &redis.Z{Score: score, Member: sessionID}).Err()
}

// GetChannelActiveSessionCount removes stale sessions and returns the active count.
func GetChannelActiveSessionCount(channelID int, idleTimeoutSeconds int) (int64, error) {
	if !RedisEnabled {
		return 0, nil
	}
	ctx := context.Background()
	key := channelSessionsKey(channelID)
	cutoff := float64(time.Now().Unix() - int64(idleTimeoutSeconds))
	if err := RDB.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%f", cutoff)).Err(); err != nil {
		return 0, err
	}
	return RDB.ZCard(ctx, key).Result()
}

// DeleteChannelSessions removes all session tracking for a channel (e.g. on disable).
func DeleteChannelSessions(channelID int) error {
	if !RedisEnabled {
		return nil
	}
	ctx := context.Background()
	return RDB.Del(ctx, channelSessionsKey(channelID)).Err()
}
