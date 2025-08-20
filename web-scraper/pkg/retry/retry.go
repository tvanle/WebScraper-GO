package retry

import (
	"errors"
	"math"
	"net"
	"time"
)

type RetryStrategy interface {
	ShouldRetry(err error, attempt int) bool
	NextDelay(attempt int) time.Duration
	MaxAttempts() int
}

type ExponentialBackoff struct {
	maxAttempts  int
	initialDelay time.Duration
	maxDelay     time.Duration
	multiplier   float64
}

type Config struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
}

func NewExponentialBackoff(config Config) *ExponentialBackoff {
	if config.Multiplier == 0 {
		config.Multiplier = 2
	}
	if config.InitialDelay == 0 {
		config.InitialDelay = time.Second
	}
	if config.MaxDelay == 0 {
		config.MaxDelay = 30 * time.Second
	}
	
	return &ExponentialBackoff{
		maxAttempts:  config.MaxAttempts,
		initialDelay: config.InitialDelay,
		maxDelay:     config.MaxDelay,
		multiplier:   config.Multiplier,
	}
}

func (e *ExponentialBackoff) ShouldRetry(err error, attempt int) bool {
	if attempt >= e.maxAttempts {
		return false
	}
	
	return isRetryableError(err)
}

func (e *ExponentialBackoff) NextDelay(attempt int) time.Duration {
	delay := float64(e.initialDelay) * math.Pow(e.multiplier, float64(attempt))
	
	if delay > float64(e.maxDelay) {
		return e.maxDelay
	}
	
	return time.Duration(delay)
}

func (e *ExponentialBackoff) MaxAttempts() int {
	return e.maxAttempts
}

type LinearBackoff struct {
	maxAttempts int
	delay       time.Duration
}

func NewLinearBackoff(maxAttempts int, delay time.Duration) *LinearBackoff {
	return &LinearBackoff{
		maxAttempts: maxAttempts,
		delay:       delay,
	}
}

func (l *LinearBackoff) ShouldRetry(err error, attempt int) bool {
	if attempt >= l.maxAttempts {
		return false
	}
	
	return isRetryableError(err)
}

func (l *LinearBackoff) NextDelay(attempt int) time.Duration {
	return l.delay * time.Duration(attempt+1)
}

func (l *LinearBackoff) MaxAttempts() int {
	return l.maxAttempts
}

type CustomRetry struct {
	retryFunc func(error, int) (bool, time.Duration)
	maxAttempts int
}

func Custom(retryFunc func(error, int) (bool, time.Duration)) *CustomRetry {
	return &CustomRetry{
		retryFunc: retryFunc,
		maxAttempts: 10,
	}
}

func (c *CustomRetry) ShouldRetry(err error, attempt int) bool {
	shouldRetry, _ := c.retryFunc(err, attempt)
	return shouldRetry
}

func (c *CustomRetry) NextDelay(attempt int) time.Duration {
	_, delay := c.retryFunc(nil, attempt)
	return delay
}

func (c *CustomRetry) MaxAttempts() int {
	return c.maxAttempts
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Temporary() || netErr.Timeout()
	}
	
	return true
}

type NoRetry struct{}

func NewNoRetry() *NoRetry {
	return &NoRetry{}
}

func (n *NoRetry) ShouldRetry(err error, attempt int) bool {
	return false
}

func (n *NoRetry) NextDelay(attempt int) time.Duration {
	return 0
}

func (n *NoRetry) MaxAttempts() int {
	return 1
}