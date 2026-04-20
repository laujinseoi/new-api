package common

import (
	"context"
	"fmt"
	"time"
)

const sessionChannelKeyPrefix = "session_channel:"

func sessionChannelKey(sessionID string) string {
	return fmt.Sprintf("%s%s", sessionChannelKeyPrefix, sessionID)
}

// GetSessionChannel returns the channel ID bound to a session, or (0, false) if not found.
func GetSessionChannel(sessionID string) (int, bool, error) {
	if !RedisEnabled || sessionID == "" {
		return 0, false, nil
	}
	ctx := context.Background()
	val, err := RDB.Get(ctx, sessionChannelKey(sessionID)).Int()
	if err != nil {
		return 0, false, nil // key not found or error → not bound
	}
	return val, true, nil
}

// SetSessionChannel binds a session to a channel with a sliding TTL.
func SetSessionChannel(sessionID string, channelID int, idleTimeoutSeconds int) error {
	if !RedisEnabled || sessionID == "" {
		return nil
	}
	ctx := context.Background()
	ttl := time.Duration(idleTimeoutSeconds) * time.Second
	return RDB.Set(ctx, sessionChannelKey(sessionID), channelID, ttl).Err()
}

// RefreshSessionChannel resets the TTL on an existing session binding.
func RefreshSessionChannel(sessionID string, idleTimeoutSeconds int) error {
	if !RedisEnabled || sessionID == "" {
		return nil
	}
	ctx := context.Background()
	ttl := time.Duration(idleTimeoutSeconds) * time.Second
	return RDB.Expire(ctx, sessionChannelKey(sessionID), ttl).Err()
}

// DeleteSessionChannel removes the session-channel binding.
func DeleteSessionChannel(sessionID string) error {
	if !RedisEnabled || sessionID == "" {
		return nil
	}
	ctx := context.Background()
	return RDB.Del(ctx, sessionChannelKey(sessionID)).Err()
}

// TouchSessionChannel refreshes both the session→channel binding TTL and the channel's sorted set entry.
func TouchSessionChannel(sessionID string, channelID int, idleTimeoutSeconds int) {
	if !RedisEnabled || sessionID == "" {
		return
	}
	_ = RefreshSessionChannel(sessionID, idleTimeoutSeconds)
	_ = RefreshChannelSession(channelID, sessionID)
}
