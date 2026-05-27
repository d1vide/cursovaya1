package middleware

import (
	"sync"

	"github.com/google/uuid"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	ipLimiters   sync.Map
	userLimiters sync.Map
	rateIP       rate.Limit
	rateUser     rate.Limit
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		rateIP:   rate.Limit(30),
		rateUser: rate.Limit(10),
	}
}

func (r *RateLimiter) AllowIP(ip string) bool {
	limiter, _ := r.ipLimiters.LoadOrStore(ip, rate.NewLimiter(r.rateIP, 60))
	return limiter.(*rate.Limiter).Allow()
}

func (r *RateLimiter) AllowUser(userID uuid.UUID) bool {
	limiter, _ := r.userLimiters.LoadOrStore(userID, rate.NewLimiter(r.rateUser, 20))
	return limiter.(*rate.Limiter).Allow()
}
