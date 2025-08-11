package pdf

import (
	"e-commerce-backend/internal/order"
	"fmt"

	"github.com/jung-kurt/gofpdf"
)

// GenerateInvoice tạo một file hóa đơn PDF từ thông tin đơn hàng.
func GenerateInvoice(o *order.Order) (*gofpdf.Fpdf, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Thêm font hỗ trợ Unicode (ví dụ: DejaVu)
	// Đảm bảo bạn có file font .ttf trong dự án, ví dụ: "assets/fonts/DejaVuSans.ttf"
	pdf.AddUTF8Font("DejaVu", "", "assets/fonts/DejaVuSans.ttf")
	pdf.SetFont("DejaVu", "", 16)

	// --- Header ---
	pdf.Cell(40, 10, "HOÁ ĐƠN BÁN HÀNG")
	pdf.Ln(12)

	pdf.SetFont("DejaVu", "", 12)
	pdf.Cell(40, 10, fmt.Sprintf("Mã đơn hàng: %s", o.OrderCode))
	pdf.Ln(6)
	pdf.Cell(40, 10, fmt.Sprintf("Ngày đặt: %s", o.CreatedAt.Format("02-01-2006 15:04")))
	pdf.Ln(10)

	// --- Thông tin khách hàng ---
	pdf.Cell(40, 10, "Thông tin giao hàng:")
	pdf.Ln(6)
	pdf.SetFont("DejaVu", "", 10)
	// (Bạn cần join để lấy tên và email khách hàng trong usecase)
	// pdf.Cell(40, 6, fmt.Sprintf("Khách hàng: %s", customerName))
	// pdf.Ln(5)
	// pdf.Cell(40, 6, fmt.Sprintf("Email: %s", customerEmail))
	// pdf.Ln(5)
	pdf.MultiCell(0, 5, fmt.Sprintf("Địa chỉ: %s", o.ShippingAddress), "", "", false)
	pdf.Ln(10)

	// --- Bảng chi tiết sản phẩm ---
	pdf.SetFont("DejaVu", "", 12)
	pdf.SetFillColor(240, 240, 240)
	pdf.CellFormat(100, 7, "Sản phẩm", "1", 0, "L", true, 0, "")
	pdf.CellFormat(30, 7, "Số lượng", "1", 0, "C", true, 0, "")
	pdf.CellFormat(30, 7, "Đơn giá", "1", 0, "C", true, 0, "")
	pdf.CellFormat(30, 7, "Thành tiền", "1", 0, "C", true, 0, "")
	pdf.Ln(-1)

	pdf.SetFont("DejaVu", "", 10)
	for _, item := range o.Items {
		// (Bạn cần join để lấy tên sản phẩm trong usecase)
		productName := fmt.Sprintf("Sản phẩm ID %d", item.ProductVariantID)

		// Xử lý xuống dòng cho tên sản phẩm dài
		lines := pdf.SplitText(productName, 100)
		height := float64(len(lines)) * 5.0

		pdf.CellFormat(100, height, productName, "LR", 0, "L", false, 0, "")
		pdf.CellFormat(30, height, fmt.Sprintf("%d", item.Quantity), "LR", 0, "C", false, 0, "")
		pdf.CellFormat(30, height, formatCurrency(item.Price), "LR", 0, "R", false, 0, "")
		pdf.CellFormat(30, height, formatCurrency(item.Price*float64(item.Quantity)), "LR", 0, "R", false, 0, "")
		pdf.Ln(height)
	}
	// Vẽ đường kẻ dưới cùng của bảng
	pdf.CellFormat(190, 0, "", "T", 0, "", false, 0, "")
	pdf.Ln(10)

	// --- Phần tổng kết ---
	pdf.SetFont("DejaVu", "", 11)
	drawTotalLine(pdf, "Tạm tính:", formatCurrency(o.SubTotal))
	drawTotalLine(pdf, "Giảm giá (Voucher):", fmt.Sprintf("- %s", formatCurrency(o.DiscountAmount)))
	pdf.Ln(2)

	pdf.SetFont("DejaVu", "B", 12) // In đậm
	drawTotalLine(pdf, "Tổng cộng:", formatCurrency(o.TotalAmount))

	return pdf, pdf.Error()
}

// formatCurrency định dạng số thành chuỗi tiền tệ.
func formatCurrency(amount float64) string {
	// Logic đơn giản, có thể thay bằng thư viện chuyên nghiệp hơn
	str := fmt.Sprintf("%.0f VND", amount)
	return str
}

// drawTotalLine là hàm helper để vẽ các dòng tổng tiền.
func drawTotalLine(pdf *gofpdf.Fpdf, label string, value string) {
	pdf.Cell(130, 8, "")
	pdf.CellFormat(30, 8, label, "", 0, "L", false, 0, "")
	pdf.CellFormat(30, 8, value, "", 0, "R", false, 0, "")
	pdf.Ln(6)
}
