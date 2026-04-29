package vnpayprovider

var ResponseCodes = map[string]string{
	"00": "Giao dịch thành công",
	"07": "Trừ tiền thành công, nghi ngờ gian lận",
	"09": "Thẻ chưa đăng ký Internet Banking",
	"10": "Xác thực sai quá số lần",
	"11": "Hết hạn chờ thanh toán",
	"12": "Thẻ bị khóa",
	"24": "Khách hàng hủy",
	"51": "Không đủ số dư",
	"65": "Vượt hạn mức ngày",
	"75": "Bank đang bảo trì",
	"79": "Sai mật khẩu thanh toán",
	"99": "Lỗi khác",
}
