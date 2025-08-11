package http

import (
	"bytes"
	"context"
	"e-commerce-backend/internal/platform/middleware"
	"e-commerce-backend/internal/user"
	"e-commerce-backend/internal/voucher"
	"e-commerce-backend/pkg/common"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// ========= MOCKS =========

type mockVoucherUsecase struct {
	mock.Mock
}

func (m *mockVoucherUsecase) Create(ctx context.Context, req voucher.CreateVoucherRequest) (*voucher.Voucher, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.Voucher), args.Error(1)
}
func (m *mockVoucherUsecase) BulkCreate(ctx context.Context, req voucher.BulkCreateVoucherRequest) (*voucher.BulkCreateVoucherResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.BulkCreateVoucherResponse), args.Error(1)
}
func (m *mockVoucherUsecase) Update(ctx context.Context, voucherID int64, req voucher.UpdateVoucherRequest) (*voucher.Voucher, error) {
	args := m.Called(ctx, voucherID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.Voucher), args.Error(1)
}
func (m *mockVoucherUsecase) Delete(ctx context.Context, voucherID int64) error {
	return m.Called(ctx, voucherID).Error(0)
}
func (m *mockVoucherUsecase) UpdateStatus(ctx context.Context, voucherID int64, isActive bool) error {
	return m.Called(ctx, voucherID, isActive).Error(0)
}
func (m *mockVoucherUsecase) ListAvailableForUser(ctx context.Context, userID int64) ([]voucher.VoucherPublicView, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]voucher.VoucherPublicView), args.Error(1)
}
func (m *mockVoucherUsecase) ApplyToCart(ctx context.Context, userID int64, code string) (*voucher.ApplyVoucherResponse, error) {
	args := m.Called(ctx, userID, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.ApplyVoucherResponse), args.Error(1)
}

func (m *mockVoucherUsecase) GetByCode(ctx context.Context, code string) (*voucher.Voucher, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*voucher.Voucher), args.Error(1)
}

type mockLogger struct{}

func (m *mockLogger) Info(msg string, fields ...zap.Field)             {}
func (m *mockLogger) Error(msg string, err error, fields ...zap.Field) {}
func (m *mockLogger) Warn(msg string, fields ...zap.Field)             {}
func (m *mockLogger) Debug(msg string, fields ...zap.Field)            {}
func (m *mockLogger) Fatal(msg string, err error, fields ...zap.Field) {}
func (m *mockLogger) Sync() error                                      { return nil }

func setupTestRouter(uc voucher.UsecaseInterface, mw ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	router.Use(mw...)
	handler := NewVoucherHandler(uc, &mockLogger{})

	adminRoutes := router.Group("/vouchers")
	{
		adminRoutes.POST("", handler.Create)
		adminRoutes.POST("/bulk", handler.BulkCreate)
		adminRoutes.PUT("/:id", handler.Update)
		adminRoutes.PATCH("/:id/status", handler.UpdateStatus)
		adminRoutes.DELETE("/:id", handler.Delete)
	}
	clientRoutes := router.Group("/")
	{
		clientRoutes.GET("/vouchers", handler.ListAvailable)
		clientRoutes.POST("/cart/apply-voucher", handler.ApplyToCart)
	}
	return router
}

// ========= TEST CASES =========

func TestVoucherHandler_AdminRoutes(t *testing.T) {
	t.Run("POST /vouchers - Tạo thành công", func(t *testing.T) {
		mockUsecase := new(mockVoucherUsecase)
		router := setupTestRouter(mockUsecase)
		reqBody := voucher.CreateVoucherRequest{
			Type: voucher.FixedAmount, Value: 1, Quantity: 1, StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Description: "desc", ApplyTo: voucher.ApplyToAll,
		}

		// Sử dụng MatchedBy để so khớp các trường quan trọng
		mockUsecase.On("Create", mock.Anything, mock.MatchedBy(func(req voucher.CreateVoucherRequest) bool {
			return req.Description == "desc" && req.ApplyTo == voucher.ApplyToAll
		})).Return(&voucher.Voucher{ID: 1}, nil).Once()

		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/vouchers", bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusCreated, rr.Code)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("POST /vouchers/bulk - Tạo hàng loạt thành công", func(t *testing.T) {
		mockUsecase := new(mockVoucherUsecase)
		router := setupTestRouter(mockUsecase)
		reqBody := voucher.BulkCreateVoucherRequest{
			NumberOfVouchers: 5, Type: voucher.FixedAmount, Value: 1, Quantity: 1, StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Description: "desc bulk", ApplyTo: voucher.ApplyToAll,
		}
		mockResponse := &voucher.BulkCreateVoucherResponse{SuccessfulCreations: 5}

		mockUsecase.On("BulkCreate", mock.Anything, mock.MatchedBy(func(req voucher.BulkCreateVoucherRequest) bool {
			return req.NumberOfVouchers == 5 && req.Description == "desc bulk"
		})).Return(mockResponse, nil).Once()

		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/vouchers/bulk", bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusCreated, rr.Code)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("PUT /vouchers/:id - Cập nhật thành công", func(t *testing.T) {
		mockUsecase := new(mockVoucherUsecase)
		router := setupTestRouter(mockUsecase)
		voucherID := int64(1)
		reqBody := voucher.UpdateVoucherRequest{
			Type: voucher.FixedAmount, Value: 1, Quantity: 1, StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Description: "desc new", ApplyTo: voucher.ApplyToAll,
		}

		mockUsecase.On("Update", mock.Anything, voucherID, mock.MatchedBy(func(req voucher.UpdateVoucherRequest) bool {
			return req.Description == "desc new"
		})).Return(&voucher.Voucher{ID: voucherID, Description: "desc new"}, nil).Once()

		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("/vouchers/%d", voucherID), bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("PATCH /vouchers/:id/status - Cập nhật trạng thái thành công", func(t *testing.T) {
		mockUsecase := new(mockVoucherUsecase)
		router := setupTestRouter(mockUsecase)
		voucherID := int64(1)
		reqBody := voucher.UpdateVoucherStatusRequest{IsActive: false}

		mockUsecase.On("UpdateStatus", mock.Anything, voucherID, false).Return(nil).Once()

		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPatch, fmt.Sprintf("/vouchers/%d/status", voucherID), bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusNoContent, rr.Code)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("DELETE /vouchers/:id - Xóa thành công", func(t *testing.T) {
		mockUsecase := new(mockVoucherUsecase)
		router := setupTestRouter(mockUsecase)
		voucherID := int64(1)

		mockUsecase.On("Delete", mock.Anything, voucherID).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("/vouchers/%d", voucherID), nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusNoContent, rr.Code)
		mockUsecase.AssertExpectations(t)
	})
}

func TestVoucherHandler_ClientRoutes(t *testing.T) {
	authMiddleware := func(c *gin.Context) {
		claims := &user.Claims{UserID: 123}
		ctx := context.WithValue(c.Request.Context(), common.ClaimsContextKey, claims)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}

	t.Run("POST /cart/apply-voucher - Áp dụng thành công", func(t *testing.T) {
		mockUsecase := new(mockVoucherUsecase)
		router := setupTestRouter(mockUsecase, authMiddleware)
		reqBody := voucher.ApplyVoucherRequest{Code: "VALIDCODE"}
		mockResponse := &voucher.ApplyVoucherResponse{IsValid: true}

		mockUsecase.On("ApplyToCart", mock.Anything, int64(123), "VALIDCODE").Return(mockResponse, nil).Once()

		jsonBody, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/cart/apply-voucher", bytes.NewBuffer(jsonBody))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("GET /vouchers - Lấy danh sách thành công", func(t *testing.T) {
		mockUsecase := new(mockVoucherUsecase)
		router := setupTestRouter(mockUsecase, authMiddleware)
		mockResponse := []voucher.VoucherPublicView{{Code: "SALE50K"}, {Code: "FREESHIP"}}

		mockUsecase.On("ListAvailableForUser", mock.Anything, int64(123)).Return(mockResponse, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/vouchers", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)
		var results []voucher.VoucherPublicView
		json.Unmarshal(rr.Body.Bytes(), &results)
		assert.Len(t, results, 2)
		mockUsecase.AssertExpectations(t)
	})
}
