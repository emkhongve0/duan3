package usecase

import (
	"context"
	"e-commerce-backend/internal/category"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Repository ---
type mockCategoryRepository struct {
	mock.Mock
}

func (m *mockCategoryRepository) Create(ctx context.Context, cat *category.Category) error {
	args := m.Called(ctx, cat)
	if cat != nil {
		cat.ID = 1 // Giả lập CSDL trả về ID
	}
	return args.Error(0)
}

func (m *mockCategoryRepository) GetByID(ctx context.Context, id int64) (*category.Category, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*category.Category), args.Error(1)
}

func (m *mockCategoryRepository) GetByName(ctx context.Context, name string) (*category.Category, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*category.Category), args.Error(1)
}

func (m *mockCategoryRepository) GetAll(ctx context.Context) ([]category.Category, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]category.Category), args.Error(1)
}

func (m *mockCategoryRepository) Update(ctx context.Context, cat *category.Category) error {
	args := m.Called(ctx, cat)
	return args.Error(0)
}

func (m *mockCategoryRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// --- Test Cases ---

func TestCategoryUsecase_Create(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	usecase := NewCategoryUsecase(mockRepo)
	ctx := context.Background()

	t.Run("Tạo thành công", func(t *testing.T) {
		req := category.CreateCategoryRequest{Name: "Áo Khoác"}
		// Giả lập GetByName không tìm thấy gì (trả về nil, nil)
		mockRepo.On("GetByName", ctx, req.Name).Return(nil, nil).Once()
		// Giả lập Create thành công
		mockRepo.On("Create", ctx, mock.AnythingOfType("*category.Category")).Return(nil).Once()

		cat, err := usecase.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, cat)
		assert.Equal(t, req.Name, cat.Name)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Thất bại do tên đã tồn tại", func(t *testing.T) {
		req := category.CreateCategoryRequest{Name: "Áo Khoác"}
		existingCat := &category.Category{ID: 2, Name: "Áo Khoác"}
		// Giả lập GetByName tìm thấy một danh mục đã có
		mockRepo.On("GetByName", ctx, req.Name).Return(existingCat, nil).Once()

		cat, err := usecase.Create(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, cat)
		assert.Equal(t, category.ErrCategoryExists, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestCategoryUsecase_Update(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	usecase := NewCategoryUsecase(mockRepo)
	ctx := context.Background()
	catID := int64(1)

	t.Run("Cập nhật thành công", func(t *testing.T) {
		req := category.UpdateCategoryRequest{Name: "Phụ Kiện Mới"}
		originalCat := &category.Category{ID: catID, Name: "Phụ Kiện Cũ"}

		// Giả lập GetByID tìm thấy danh mục cần cập nhật
		mockRepo.On("GetByID", ctx, catID).Return(originalCat, nil).Once()
		// Giả lập GetByName không tìm thấy tên mới (an toàn để đổi)
		mockRepo.On("GetByName", ctx, req.Name).Return(nil, nil).Once()
		// Giả lập Update thành công
		mockRepo.On("Update", ctx, mock.AnythingOfType("*category.Category")).Return(nil).Once()

		updatedCat, err := usecase.Update(ctx, catID, req)

		assert.NoError(t, err)
		assert.NotNil(t, updatedCat)
		assert.Equal(t, req.Name, updatedCat.Name)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Thất bại do không tìm thấy danh mục", func(t *testing.T) {
		req := category.UpdateCategoryRequest{Name: "Tên không quan trọng"}
		// Giả lập GetByID trả về lỗi not found
		mockRepo.On("GetByID", ctx, catID).Return(nil, category.ErrCategoryNotFound).Once()

		cat, err := usecase.Update(ctx, catID, req)

		assert.Error(t, err)
		assert.Nil(t, cat)
		assert.Equal(t, category.ErrCategoryNotFound, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestCategoryUsecase_Delete(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	usecase := NewCategoryUsecase(mockRepo)
	ctx := context.Background()
	catID := int64(1)

	t.Run("Xóa thành công", func(t *testing.T) {
		// Giả lập tìm thấy danh mục trước khi xóa
		mockRepo.On("GetByID", ctx, catID).Return(&category.Category{ID: catID}, nil).Once()
		// Giả lập xóa thành công
		mockRepo.On("Delete", ctx, catID).Return(nil).Once()

		err := usecase.Delete(ctx, catID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}
