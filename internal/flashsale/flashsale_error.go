package flashsale

import (
	"e-commerce-backend/pkg/apperror"
	"net/http"
)

var (
	ErrNotFound       = apperror.NewError(http.StatusNotFound, "Chương trình flash sale không tồn tại.", nil)
	ErrProductInSale  = apperror.NewError(http.StatusConflict, "Sản phẩm đã có trong chương trình flash sale này.", nil)
	ErrProductGeneric = apperror.NewError(http.StatusInternalServerError, "Lỗi xử lý sản phẩm flash sale.", nil)
)
