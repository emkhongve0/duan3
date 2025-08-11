package middleware

import (
	"e-commerce-backend/pkg/apperror"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// attemptInfo giờ đây sẽ theo dõi số lần F5 trong một khoảng thời gian.
type attemptInfo struct {
	fastRefreshCount  int       // Đếm số lần F5 nhanh liên tục.
	windowStart       time.Time // Thời điểm bắt đầu cửa sổ 1 phút.
	lockedUntil       time.Time // Thời điểm IP bị khóa.
	lockoutMultiplier int       // Số lần đã bị khóa để tính thời gian chờ lũy tiến.
}

var (
	timeoutStore = make(map[string]*attemptInfo)
	storeMutex   = &sync.Mutex{}
)

// ProgressiveTimeoutMiddleware tạo một middleware để xử lý việc F5 liên tục.
func ProgressiveTimeoutMiddleware() gin.HandlerFunc {
	const (
		// Ngưỡng vi phạm: 10 lần F5 nhanh.
		refreshLimit = 10
		// Cửa sổ thời gian để theo dõi: 1 phút.
		timeWindow = 1 * time.Minute
		// Thời gian chờ ban đầu.
		baseLockoutDuration = 20 * time.Second
	)

	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()

		storeMutex.Lock()
		defer storeMutex.Unlock()

		info, exists := timeoutStore[clientIP]

		// 1. Kiểm tra xem IP có đang bị khóa không.
		if exists && now.Before(info.lockedUntil) {
			remainingSeconds := int(time.Until(info.lockedUntil).Seconds())
			errMsg := fmt.Sprintf("Bạn đã thao tác quá nhanh. Vui lòng thử lại sau %d giây.", remainingSeconds)
			err := apperror.NewError(http.StatusTooManyRequests, errMsg, nil)
			c.Header("Retry-After", fmt.Sprintf("%d", remainingSeconds))
			c.AbortWithStatusJSON(err.StatusCode, err)
			return
		}

		// 2. Nếu không có thông tin hoặc đã hết hạn khóa, xử lý request mới.
		if !exists || now.After(info.windowStart.Add(timeWindow)) {
			// Lần đầu truy cập hoặc cửa sổ 1 phút đã qua, reset lại.
			timeoutStore[clientIP] = &attemptInfo{
				fastRefreshCount:  1,
				windowStart:       now,
				lockoutMultiplier: 0, // Reset số lần bị khóa
			}
		} else {
			// Vẫn trong cửa sổ 1 phút, tăng bộ đếm.
			info.fastRefreshCount++

			// 3. Nếu vi phạm ngưỡng, bắt đầu khóa.
			if info.fastRefreshCount >= refreshLimit {
				info.lockoutMultiplier++ // Tăng số lần bị khóa lên

				// Thời gian khóa = 20s * (2^(số lần bị khóa - 1))
				lockoutPower := 1
				if info.lockoutMultiplier > 1 {
					lockoutPower = 1 << (info.lockoutMultiplier - 1) // 2^(n-1)
				}

				lockoutDuration := baseLockoutDuration * time.Duration(lockoutPower)
				info.lockedUntil = now.Add(lockoutDuration)

				// Reset lại bộ đếm cho lần vi phạm tiếp theo.
				info.fastRefreshCount = 0
				info.windowStart = now

				// Trả về lỗi ngay lập tức.
				remainingSeconds := int(lockoutDuration.Seconds())
				errMsg := fmt.Sprintf("Bạn đã thao tác quá nhanh. Vui lòng thử lại sau %d giây.", remainingSeconds)
				err := apperror.NewError(http.StatusTooManyRequests, errMsg, nil)
				c.Header("Retry-After", fmt.Sprintf("%d", remainingSeconds))
				c.AbortWithStatusJSON(err.StatusCode, err)
				return
			}
		}

		c.Next()
	}
}
