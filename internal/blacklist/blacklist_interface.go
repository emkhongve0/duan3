package blacklist

import "context"

// Repository định nghĩa các phương thức truy vấn CSDL cho blacklist.
type Repository interface {
	IsBlocked(ctx context.Context, itemType BlacklistType, value string) (bool, error)
	// (Có thể thêm các hàm Add, Remove cho admin quản lý sau)
}

// Usecase định nghĩa logic nghiệp vụ cho blacklist.
type Usecase interface {
	IsBlocked(ctx context.Context, itemType BlacklistType, value string) (bool, error)
}
