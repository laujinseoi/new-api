package service

import (
	"math"
	"sync"
	"time"
)

const (
	windowMinutes             = 5
	maxLatencyMs              = 10000
	recoveryThresholdSeconds  = 120
)

type HealthEvent struct {
	Timestamp time.Time
	Success   bool
	LatencyMs int
}

type ChannelHealthData struct {
	mu     sync.RWMutex
	events []HealthEvent
}

type ChannelHealthSummary struct {
	ChannelID     int     `json:"channel_id"`
	HealthScore   float64 `json:"health_score"`
	ErrorRate     float64 `json:"error_rate"`
	AvgLatencyMs  int     `json:"avg_latency_ms"`
	CurrentRPM    int     `json:"current_rpm"`
	RequestCount  int     `json:"request_count"`
}

type ChannelHealthTracker struct {
	data sync.Map
}

var globalTracker *ChannelHealthTracker
var trackerOnce sync.Once

func GetHealthTracker() *ChannelHealthTracker {
	trackerOnce.Do(func() {
		globalTracker = &ChannelHealthTracker{}
	})
	return globalTracker
}

func (t *ChannelHealthTracker) RecordOutcome(channelID int, success bool, latencyMs int) {
	val, _ := t.data.LoadOrStore(channelID, &ChannelHealthData{})
	data := val.(*ChannelHealthData)

	data.mu.Lock()
	defer data.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-time.Duration(windowMinutes) * time.Minute)

	newEvents := []HealthEvent{{Timestamp: now, Success: success, LatencyMs: latencyMs}}
	for _, e := range data.events {
		if e.Timestamp.After(cutoff) {
			newEvents = append(newEvents, e)
		}
	}
	data.events = newEvents
}

func (t *ChannelHealthTracker) GetHealthScore(channelID int) float64 {
	val, ok := t.data.Load(channelID)
	if !ok {
		return 1.0
	}
	data := val.(*ChannelHealthData)

	data.mu.RLock()
	defer data.mu.RUnlock()

	if len(data.events) == 0 {
		return 1.0
	}

	successCount := 0
	totalLatency := 0
	for _, e := range data.events {
		if e.Success {
			successCount++
		}
		totalLatency += e.LatencyMs
	}

	successRate := float64(successCount) / float64(len(data.events))
	avgLatency := float64(totalLatency) / float64(len(data.events))
	latencyScore := 1.0 - math.Min(avgLatency/float64(maxLatencyMs), 1.0)

	return successRate*0.7 + latencyScore*0.3
}

func (t *ChannelHealthTracker) GetChannelHealthSummary(channelID int) ChannelHealthSummary {
	val, ok := t.data.Load(channelID)
	if !ok {
		return ChannelHealthSummary{
			ChannelID:    channelID,
			HealthScore:  1.0,
			ErrorRate:    0.0,
			AvgLatencyMs: 0,
			CurrentRPM:   0,
			RequestCount: 0,
		}
	}
	data := val.(*ChannelHealthData)

	data.mu.RLock()
	defer data.mu.RUnlock()

	if len(data.events) == 0 {
		return ChannelHealthSummary{
			ChannelID:    channelID,
			HealthScore:  1.0,
			ErrorRate:    0.0,
			AvgLatencyMs: 0,
			CurrentRPM:   0,
			RequestCount: 0,
		}
	}

	successCount := 0
	totalLatency := 0
	for _, e := range data.events {
		if e.Success {
			successCount++
		}
		totalLatency += e.LatencyMs
	}

	errorRate := 1.0 - float64(successCount)/float64(len(data.events))
	avgLatency := totalLatency / len(data.events)
	rpm := t.GetCurrentRPM(channelID)

	return ChannelHealthSummary{
		ChannelID:    channelID,
		HealthScore:  t.GetHealthScore(channelID),
		ErrorRate:    errorRate,
		AvgLatencyMs: avgLatency,
		CurrentRPM:   rpm,
		RequestCount: len(data.events),
	}
}

func (t *ChannelHealthTracker) GetAllHealthSummaries() []ChannelHealthSummary {
	var summaries []ChannelHealthSummary
	t.data.Range(func(key, value interface{}) bool {
		channelID := key.(int)
		summaries = append(summaries, t.GetChannelHealthSummary(channelID))
		return true
	})
	return summaries
}

func (t *ChannelHealthTracker) GetCurrentRPM(channelID int) int {
	val, ok := t.data.Load(channelID)
	if !ok {
		return 0
	}
	data := val.(*ChannelHealthData)

	data.mu.RLock()
	defer data.mu.RUnlock()

	now := time.Now()
	oneMinuteAgo := now.Add(-time.Minute)
	count := 0
	for _, e := range data.events {
		if e.Timestamp.After(oneMinuteAgo) {
			count++
		}
	}
	return count
}

func StartHealthRecoveryRoutine() {
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			tracker := GetHealthTracker()
			tracker.data.Range(func(key, value interface{}) bool {
				channelID := key.(int)
				data := value.(*ChannelHealthData)

				data.mu.Lock()
				if len(data.events) > 0 {
					lastEvent := data.events[0]
					for _, e := range data.events {
						if e.Timestamp.After(lastEvent.Timestamp) {
							lastEvent = e
						}
					}

					idleTime := time.Since(lastEvent.Timestamp).Seconds()
					if idleTime > recoveryThresholdSeconds {
						score := tracker.GetHealthScore(channelID)
						if score < 0.5 {
							data.events = append(data.events, HealthEvent{
								Timestamp: time.Now(),
								Success:   true,
								LatencyMs: 1000,
							})
						}
					}
				}
				data.mu.Unlock()
				return true
			})
		}
	}()
}
