package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	ginmiddleware "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

// RateLimiterMiddleware tạo một middleware giới hạn tần suất truy cập.
// formattedRate: Chuỗi định dạng tần suất, ví dụ: "10-M", "5-S"...
func RateLimiterMiddleware(formattedRate string) gin.HandlerFunc {
	rate, err := limiter.NewRateFromFormatted(formattedRate)
	if err != nil {
		panic(err)
	}

	store := memory.NewStore()
	middleware := ginmiddleware.NewMiddleware(limiter.New(store, rate))

	return middleware
}