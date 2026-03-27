package resilience

import (
	"sync"
	"time"
)

type EmergencyBucket struct {
	mu       sync.Mutex
	capacity uint64
	refill   uint64
	buckets  map[string]*bucketState
}

type bucketState struct {
	tokens  float64
	last    time.Time
	expires time.Time
}

func NewEmergencyBucket(capacity, refill uint64) *EmergencyBucket {
	return &EmergencyBucket{
		capacity: capacity,
		refill:   refill,
		buckets:  make(map[string]*bucketState),
	}
}

func (e *EmergencyBucket) Take(key string, now time.Time, cost uint64) (allowed bool, remaining uint64, retryAfter time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cost == 0 {
		cost = 1
	}
	state, ok := e.buckets[key]
	if !ok || now.After(state.expires) {
		state = &bucketState{
			tokens:  float64(e.capacity),
			last:    now,
			expires: now.Add(5 * time.Minute),
		}
		e.buckets[key] = state
	}

	elapsed := now.Sub(state.last).Seconds()
	if elapsed > 0 {
		state.tokens += elapsed * float64(e.refill)
		if state.tokens > float64(e.capacity) {
			state.tokens = float64(e.capacity)
		}
		state.last = now
	}

	if state.tokens >= float64(cost) {
		state.tokens -= float64(cost)
		return true, uint64(state.tokens), 0
	}

	deficit := float64(cost) - state.tokens
	if e.refill == 0 {
		return false, 0, time.Minute
	}
	retry := time.Duration(deficit/float64(e.refill)*float64(time.Second)) * time.Nanosecond
	return false, 0, retry
}
