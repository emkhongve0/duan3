package product

import (
	"e-commerce-backend/pkg/apperror"
	"net/http"
)

var (
	ErrProductNotFound     = apperror.NewError(http.StatusNotFound, "Không tìm thấy sản phẩm.", nil)
	ErrCannotCreateProduct = apperror.NewError(http.StatusInternalServerError, "Lỗi: Không thể tạo sản phẩm.", nil)
	ErrCannotUpdateProduct = apperror.NewError(http.StatusInternalServerError, "Lỗi: Không thể cập nhật sản phẩm.", nil)
	ErrCannotDeleteProduct = apperror.NewError(http.StatusInternalServerError, "Lỗi: Không thể xóa sản phẩm.", nil)
	ErrCannotListProducts  = apperror.NewError(http.StatusInternalServerError, "Lỗi: Không thể lấy danh sách sản phẩm.", nil)
)
