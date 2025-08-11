package blacklist

import "time"

// BlacklistType định nghĩa các loại giá trị có thể bị chặn.
type BlacklistType string

const (
	IP    BlacklistType = "ip"
	Email BlacklistType = "email"
	// Có thể mở rộng thêm: UserID, DeviceID, ...
)

// Blacklist là entity đại diện cho một mục trong danh sách đen.
type Blacklist struct {
	ID        int64
	Type      BlacklistType
	Value     string
	Reason    *string
	ExpiresAt *time.Time
	CreatedAt time.Time
}
