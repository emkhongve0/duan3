// file: internal/cart/delivery/http/handler.go
package http

import (
	"e-commerce-backend/internal/cart"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common" // Thêm import common
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	uc cart.Usecase // Sử dụng interface đã định nghĩa
}

func NewCartHandler(uc cart.Usecase) *CartHandler {
	return &CartHandler{uc: uc}
}

// getUserIDFromContext là một hàm helper để lấy userID một cách nhất quán.
func (h *CartHandler) getUserIDFromContext(c *gin.Context) (int64, bool) {
	claimsValue := c.Request.Context().Value(common.ClaimsContextKey)
	claims, ok := claimsValue.(*user.Claims)
	if !ok || claims == nil {
		c.Error(apperror.ErrUnauthorized(nil))
		return 0, false
	}
	return claims.UserID, true
}

// UpdateItemQuantity godoc
// @Summary      Cập nhật số lượng sản phẩm trong giỏ hàng
// @Tags         Cart
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        itemId path int true "ID của sản phẩm trong giỏ hàng"
// @Param        item body cart.UpdateItemRequest true "Số lượng mới"
// @Success      204 "No Content"
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy sản phẩm trong giỏ"
// @Router       /cart/items/{itemId} [put]
func (h *CartHandler) UpdateItemQuantity(c *gin.Context) {
	userID, ok := h.getUserIDFromContext(c)
	if !ok {
		return
	}

	cartItemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	var req cart.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	if err := h.uc.UpdateItemQuantity(c.Request.Context(), userID, cartItemID, req.Quantity); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// RemoveItem godoc
// @Summary      Xóa sản phẩm khỏi giỏ hàng
// @Tags         Cart
// @Security     BearerAuth
// @Produce      json
// @Param        itemId path int true "ID của sản phẩm trong giỏ hàng"
// @Success      204 "No Content"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      403 {object} apperror.AppError "Không có quyền"
// @Failure      404 {object} apperror.AppError "Không tìm thấy sản phẩm trong giỏ"
// @Router       /cart/items/{itemId} [delete]
func (h *CartHandler) RemoveItem(c *gin.Context) {
	userID, ok := h.getUserIDFromContext(c)
	if !ok {
		return
	}

	cartItemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
	if err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	if err := h.uc.RemoveItem(c.Request.Context(), userID, cartItemID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// AddToCart godoc
// @Summary      Thêm sản phẩm vào giỏ hàng
// @Description  Thêm một sản phẩm (hoặc cập nhật số lượng) vào giỏ hàng của người dùng.
// @Tags         Cart
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        item body cart.AddToCartRequest true "Thông tin sản phẩm cần thêm"
// @Success      204 "No Content"
// @Failure      400 {object} apperror.AppError "Dữ liệu không hợp lệ hoặc hết hàng"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      404 {object} apperror.AppError "Sản phẩm không tồn tại"
// @Router       /cart/items [post]
func (h *CartHandler) AddToCart(c *gin.Context) {
	var req cart.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	userID, ok := h.getUserIDFromContext(c)
	if !ok {
		return
	}

	err := h.uc.AddToCart(c.Request.Context(), userID, req)
	if err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// GetCart godoc
// @Summary      Xem giỏ hàng
// @Description  Lấy thông tin chi tiết giỏ hàng hiện tại của người dùng, giá sản phẩm sẽ được tính toán động.
// @Tags         Cart
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} cart.CartView "Giỏ hàng chi tiết"
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      404 {object} apperror.AppError "Không tìm thấy giỏ hàng"
// @Router       /cart [get]
func (h *CartHandler) GetCart(c *gin.Context) {
	userID, ok := h.getUserIDFromContext(c)
	if !ok {
		return
	}

	cartView, err := h.uc.GetCartView(c.Request.Context(), userID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, cartView)
}
