package cart

import (
	"e-commerce-backend/pkg/apperror"
	"net/http"
)

var (
	ErrProductNotFound  = apperror.NewError(http.StatusNotFound, "Sản phẩm không tồn tại.", nil)
	ErrOutOfStock       = apperror.NewError(http.StatusBadRequest, "Sản phẩm đã hết hàng hoặc không đủ số lượng.", nil)
	ErrCartNotFound     = apperror.NewError(http.StatusNotFound, "Không tìm thấy giỏ hàng.", nil)
	ErrCannotAddToCart  = apperror.NewError(http.StatusInternalServerError, "Không thể thêm vào giỏ hàng.", nil)
	ErrForbidden        = apperror.NewError(http.StatusForbidden, "Bạn không có quyền thực hiện thao tác này.", nil)
	ErrCartItemNotFound = apperror.NewError(http.StatusNotFound, "Sản phẩm không tìm thấy trong giỏ hàng.", nil)
)
