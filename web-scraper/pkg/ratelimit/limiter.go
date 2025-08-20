package ratelimit

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type RateLimiter interface {
	Wait(ctx context.Context) error
	Allow() bool
	SetRate(requestsPerSecond int)
}

type TokenBucketLimiter struct {
	limiter *rate.Limiter
	mu      sync.RWMutex
}

func NewTokenBucket(requestsPerSecond int, burst int) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), burst),
	}
}

func (l *TokenBucketLimiter) Wait(ctx context.Context) error {
	l.mu.RLock()
	limiter := l.limiter
	l.mu.RUnlock()
	
	return limiter.Wait(ctx)
}

func (l *TokenBucketLimiter) Allow() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	return l.limiter.Allow()
}

func (l *TokenBucketLimiter) SetRate(requestsPerSecond int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	l.limiter.SetLimit(rate.Limit(requestsPerSecond))
}

type PerDomainLimiter struct {
	limiters map[string]*TokenBucketLimiter
	defaults *TokenBucketLimiter
	mu       sync.RWMutex
}

func NewPerDomain(limits map[string]int) *PerDomainLimiter {
	pdl := &PerDomainLimiter{
		limiters: make(map[string]*TokenBucketLimiter),
		defaults: NewTokenBucket(10, 20),
	}
	
	for domain, limit := range limits {
		if domain == "*" {
			pdl.defaults = NewTokenBucket(limit, limit*2)
		} else {
			pdl.limiters[domain] = NewTokenBucket(limit, limit*2)
		}
	}
	
	return pdl
}

func (l *PerDomainLimiter) WaitForDomain(ctx context.Context, domain string) error {
	limiter := l.getLimiter(domain)
	return limiter.Wait(ctx)
}

func (l *PerDomainLimiter) getLimiter(domain string) *TokenBucketLimiter {
	l.mu.RLock()
	limiter, exists := l.limiters[domain]
	l.mu.RUnlock()
	
	if exists {
		return limiter
	}
	
	return l.defaults
}

type AdaptiveLimiter struct {
	currentRate float64
	minRate     float64
	maxRate     float64
	increment   float64
	decrement   float64
	limiter     *rate.Limiter
	mu          sync.RWMutex
	lastError   time.Time
}

type AdaptiveConfig struct {
	InitialRate float64
	MinRate     float64
	MaxRate     float64
	Increment   float64
	Decrement   float64
}

func NewAdaptive(config AdaptiveConfig) *AdaptiveLimiter {
	limiter := rate.NewLimiter(rate.Limit(config.InitialRate), int(config.InitialRate*2))
	
	return &AdaptiveLimiter{
		currentRate: config.InitialRate,
		minRate:     config.MinRate,
		maxRate:     config.MaxRate,
		increment:   config.Increment,
		decrement:   config.Decrement,
		limiter:     limiter,
	}
}

func (l *AdaptiveLimiter) Wait(ctx context.Context) error {
	l.mu.RLock()
	limiter := l.limiter
	l.mu.RUnlock()
	
	return limiter.Wait(ctx)
}

func (l *AdaptiveLimiter) Allow() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	return l.limiter.Allow()
}

func (l *AdaptiveLimiter) OnSuccess() {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if time.Since(l.lastError) > time.Minute {
		newRate := l.currentRate * l.increment
		if newRate > l.maxRate {
			newRate = l.maxRate
		}
		
		if newRate != l.currentRate {
			l.currentRate = newRate
			l.limiter.SetLimit(rate.Limit(newRate))
		}
	}
}

func (l *AdaptiveLimiter) OnError() {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	l.lastError = time.Now()
	newRate := l.currentRate * l.decrement
	if newRate < l.minRate {
		newRate = l.minRate
	}
	
	if newRate != l.currentRate {
		l.currentRate = newRate
		l.limiter.SetLimit(rate.Limit(newRate))
	}
}

func (l *AdaptiveLimiter) SetRate(requestsPerSecond int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	l.currentRate = float64(requestsPerSecond)
	l.limiter.SetLimit(rate.Limit(requestsPerSecond))
}