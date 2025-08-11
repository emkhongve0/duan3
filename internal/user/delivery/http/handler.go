package http

import (
	"e-commerce-backend/internal/user"
	"e-commerce-backend/pkg/apperror"
	"e-commerce-backend/pkg/common"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type UserHandler struct {
	userUsecase user.UserUsecaseInterface
}

func NewUserHandler(uc user.UserUsecaseInterface) *UserHandler {
	return &UserHandler{userUsecase: uc}
}

// CreateUser godoc
// @Summary      Tạo người dùng mới
// @Description  Tạo một tài khoản người dùng mới dựa trên thông tin được cung cấp.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        user body user.CreateUserRequest true "Thông tin người dùng mới"
// @Success      201  {object}  user.UserResponse
// @Failure      400  {object}  apperror.AppError "Dữ liệu không hợp lệ"
// @Failure      409  {object}  apperror.AppError "Email đã tồn tại"
// @Failure      500  {object}  apperror.AppError "Lỗi hệ thống"
// @Router       /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req user.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := apperror.ErrInvalidRequest(err)
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	createdUser, err := h.userUsecase.Register(req.FullName, req.Email, req.Password)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			c.JSON(appErr.StatusCode, appErr)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Lỗi hệ thống không xác định"})
		return
	}

	res := user.UserResponse{
		ID:        createdUser.ID,
		FullName:  createdUser.FullName,
		Email:     createdUser.Email,
		CreatedAt: createdUser.CreatedAt,
	}
	c.JSON(http.StatusCreated, res)
}

// Login godoc
// @Summary      Đăng nhập tài khoản
// @Description  Xác thực người dùng và trả về một JWT access token.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        credentials body user.LoginRequest true "Thông tin đăng nhập"
// @Success      200 {object} user.LoginResponse
// @Failure      401 {object} apperror.AppError "Sai thông tin đăng nhập"
// @Failure      500 {object} apperror.AppError "Lỗi hệ thống"
// @Router       /users/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req user.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := apperror.ErrInvalidRequest(err)
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	accessToken, refreshToken, err := h.userUsecase.Login(req.Email, req.Password)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			c.JSON(appErr.StatusCode, appErr)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Lỗi hệ thống không xác định"})
		return
	}

	c.JSON(http.StatusOK, user.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// GetMyProfile godoc
// @Summary      Lấy thông tin cá nhân
// @Description  Lấy thông tin chi tiết của người dùng đang đăng nhập (yêu cầu xác thực).
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} user.UserResponse
// @Failure      401 {object} apperror.AppError "Chưa xác thực"
// @Failure      404 {object} apperror.AppError "Không tìm thấy người dùng"
// @Router       /users/me [get]
func (h *UserHandler) GetMyProfile(c *gin.Context) {
	claims, ok := c.Request.Context().Value(common.ClaimsContextKey).(jwt.MapClaims)
	if !ok {
		appErr := apperror.ErrUnauthorized(errors.New("không tìm thấy thông tin xác thực trong context"))
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		appErr := apperror.ErrUnauthorized(errors.New("token không chứa user id"))
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	foundUser, err := h.userUsecase.GetUserByID(int64(userID))
	// BẮT BUỘC PHẢI KIỂM TRA LỖI Ở ĐÂY
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			c.JSON(appErr.StatusCode, appErr)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Lỗi hệ thống không xác định"})
		return
	}

	res := user.UserResponse{
		ID:        foundUser.ID,
		FullName:  foundUser.FullName,
		Email:     foundUser.Email,
		CreatedAt: foundUser.CreatedAt,
	}
	c.JSON(http.StatusOK, res)
}

// RefreshToken godoc
// @Summary      Làm mới Access Token
// @Description  Dùng Refresh Token hợp lệ để lấy một Access Token mới.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        token body user.RefreshTokenRequest true "Refresh Token"
// @Success      200 {object} user.RefreshTokenResponse
// @Failure      401 {object} apperror.AppError "Refresh token không hợp lệ"
// @Router       /users/refresh [post]
func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req user.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := apperror.ErrInvalidRequest(err)
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	newAccessToken, err := h.userUsecase.RefreshToken(req.RefreshToken)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			c.JSON(appErr.StatusCode, appErr)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Lỗi hệ thống không xác định"})
		return
	}

	c.JSON(http.StatusOK, user.RefreshTokenResponse{AccessToken: newAccessToken})
}

// Logout godoc
// @Summary      Đăng xuất tài khoản
// @Description  Vô hiệu hóa refresh token của người dùng hiện tại.
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  apperror.AppError "Chưa xác thực"
// @Router       /users/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	claims, ok := c.Request.Context().Value(common.ClaimsContextKey).(jwt.MapClaims)
	if !ok {
		appErr := apperror.ErrUnauthorized(errors.New("không tìm thấy thông tin xác thực trong context"))
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		appErr := apperror.ErrUnauthorized(errors.New("token không chứa user id"))
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	if err := h.userUsecase.Logout(int64(userID)); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			c.JSON(appErr.StatusCode, appErr)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Lỗi hệ thống không xác định"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đăng xuất thành công."})
}

// GetViewedProducts godoc
// @Summary      Lấy danh sách sản phẩm đã xem
// @Description  Lấy danh sách các sản phẩm người dùng đã xem gần đây.
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {array} product.ProductResponse
// @Router       /users/me/viewed-products [get]
func (h *UserHandler) GetViewedProducts(c *gin.Context) {
	claims, _ := c.Request.Context().Value(common.ClaimsContextKey).(jwt.MapClaims)
	userID := int64(claims["user_id"].(float64))

	products, err := h.userUsecase.GetViewedProducts(userID)
	if err != nil {
		c.Error(err)
		return
	}

	// (Cần một hàm map sang DTO để trả về)
	c.JSON(http.StatusOK, products)
}

// VerifyEmail godoc
// @Summary      Xác thực địa chỉ email
// @Description  Người dùng nhấn vào link trong email để xác thực.
// @Tags         Users
// @Param        token query string true "Token xác thực"
// @Success      200 {object} map[string]string "Thông báo thành công và redirect"
// @Failure      400 {object} apperror.AppError "Token không hợp lệ hoặc đã hết hạn"
// @Router       /users/verify-email [get]
func (h *UserHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.Error(apperror.ErrInvalidRequest(errors.New("thiếu token")))
		return
	}

	if err := h.userUsecase.VerifyEmail(c.Request.Context(), token); err != nil {
		c.Error(err)
		return
	}

	// Trả về một trang HTML đơn giản để thông báo thành công
	html := `
		<!DOCTYPE html><html><head><title>Xác thực thành công</title>
		<meta http-equiv="refresh" content="3;url=/login"> </head><body>
		<h2>✅ Email của bạn đã được xác nhận thành công!</h2>
		<p>Đang tự động chuyển hướng về trang đăng nhập sau 3 giây...</p>
		<a href="/login">Quay lại trang đăng nhập ngay</a>
		</body></html>`
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// RequestVerificationEmail godoc
// @Summary      Yêu cầu gửi lại email xác thực
// @Description  Gửi lại email chứa link xác thực cho một tài khoản chưa được xác thực.
// @Tags         Users
// @Accept       json
// @Param        email_request body user.RequestVerificationEmailRequest true "Email cần gửi lại link"
// @Success      204 "No Content"
// @Router       /users/request-verification [post]
func (h *UserHandler) RequestVerificationEmail(c *gin.Context) {
	var req user.RequestVerificationEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.ErrInvalidRequest(err))
		return
	}

	// Luôn trả về thành công để tránh việc hacker dò xem email nào đã tồn tại.
	_ = h.userUsecase.RequestVerificationEmail(c.Request.Context(), req.Email)

	c.Status(http.StatusNoContent)
}
