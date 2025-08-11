package http

import (
	"bytes"
	"context"
	"e-commerce-backend/internal/category"
	"e-commerce-backend/internal/platform/middleware"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Usecase ---
type mockCategoryUsecase struct {
	mock.Mock
}

func (m *mockCategoryUsecase) Create(ctx context.Context, req category.CreateCategoryRequest) (*category.Category, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*category.Category), args.Error(1)
}

func (m *mockCategoryUsecase) GetByID(ctx context.Context, id int64) (*category.Category, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*category.Category), args.Error(1)
}
func (m *mockCategoryUsecase) GetAll(ctx context.Context) ([]category.Category, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]category.Category), args.Error(1)
}
func (m *mockCategoryUsecase) Update(ctx context.Context, id int64, req category.UpdateCategoryRequest) (*category.Category, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*category.Category), args.Error(1)
}
func (m *mockCategoryUsecase) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// --- Test Cases ---

func TestCategoryHandler_CreateCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Tạo thành công", func(t *testing.T) {
		mockUsecase := new(mockCategoryUsecase)
		handler := NewCategoryHandler(mockUsecase)

		req := category.CreateCategoryRequest{Name: "Quần Jeans"}
		resCat := &category.Category{ID: 1, Name: req.Name}

		mockUsecase.On("Create", mock.Anything, req).Return(resCat, nil).Once()

		rr := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rr)

		reqBody, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(reqBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.CreateCategory(c)

		assert.Equal(t, http.StatusCreated, rr.Code)
		mockUsecase.AssertExpectations(t)
	})

	t.Run("Thất bại do dữ liệu không hợp lệ", func(t *testing.T) {
		mockUsecase := new(mockCategoryUsecase) // Không cần setup On-Call vì sẽ không được gọi
		handler := NewCategoryHandler(mockUsecase)

		rr := httptest.NewRecorder()
		c, router := gin.CreateTestContext(rr)
		router.Use(middleware.ErrorHandler()) // Gắn middleware để bắt lỗi
		router.POST("/test", handler.CreateCategory)

		// Gửi một body JSON rỗng để gây ra lỗi binding
		c.Request, _ = http.NewRequest(http.MethodPost, "/test", bytes.NewBuffer([]byte(`{}`)))
		c.Request.Header.Set("Content-Type", "application/json")

		router.ServeHTTP(rr, c.Request)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestCategoryHandler_ListCategories(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockUsecase := new(mockCategoryUsecase)
	handler := NewCategoryHandler(mockUsecase)

	mockCats := []category.Category{{ID: 1, Name: "Áo Thun"}, {ID: 2, Name: "Quần Jeans"}}
	mockUsecase.On("GetAll", mock.Anything).Return(mockCats, nil).Once()

	rr := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rr)
	c.Request, _ = http.NewRequest(http.MethodGet, "/categories", nil)

	handler.ListCategories(c)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resBody []category.CategoryResponse
	json.Unmarshal(rr.Body.Bytes(), &resBody)
	assert.Len(t, resBody, 2)
	mockUsecase.AssertExpectations(t)
}

func TestCategoryHandler_DeleteCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Xóa thành công", func(t *testing.T) {
		mockUsecase := new(mockCategoryUsecase)
		handler := NewCategoryHandler(mockUsecase)
		catID := int64(1)

		mockUsecase.On("Delete", mock.Anything, catID).Return(nil).Once()

		rr := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rr)
		c.Request, _ = http.NewRequest(http.MethodDelete, fmt.Sprintf("/categories/%d", catID), nil)
		c.Params = gin.Params{{Key: "id", Value: "1"}} // Giả lập param id

		handler.DeleteCategory(c)

		assert.Equal(t, http.StatusNoContent, rr.Code)
		mockUsecase.AssertExpectations(t)
	})
}
