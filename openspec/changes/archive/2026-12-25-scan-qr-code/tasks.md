## 1. Frontend

- [x] 1.1 Module tạo và đọc địa chỉ QR, ngoài Vue; kèm test cho địa chỉ đúng, sai dạng và trống
- [x] 1.2 Thêm `uqr` và component hiện QR bằng SVG, có tên cho trình đọc màn hình và dòng hướng dẫn; đặt dưới ID và password
- [x] 1.3 Mở từ QR: xóa mã khỏi địa chỉ, bỏ token đã lưu, điền sẵn form, tự gửi yêu cầu khi room sẵn sàng
- [x] 1.4 Xử lý `hashchange`: vào room mới khi chưa nối, giữ nguyên khi đang nối hoặc đã nối

## 2. Kiểm tra

- [x] 2.1 Chạy test Go, test frontend, kiểm tra type và build; ghi lại kết quả
- [x] 2.2 Giải mã ảnh chụp QR bằng một công cụ độc lập với `uqr`, ở giao diện sáng và tối, và sau khi lấy mã mới
- [x] 2.3 Thử trong trình duyệt: mở địa chỉ từ QR tới lúc gửi được file, mã đã hết hạn, quét lại trong tab có sẵn, quét khi đang nối, địa chỉ sai dạng, và không có lỗi CSP
- [x] 2.4 Xem màn hình mã ở cỡ điện thoại và máy tính
- [x] 2.5 Cập nhật `PRODUCT.md`
- [x] 2.6 Commit; chỉ push khi PO đồng ý

## 3. Thử thật

- [x] 3.1 PO thử trên bản Render: iPhone quét QR trên MacBook bằng app Camera, MacBook chấp nhận, rồi gửi file hai chiều
- [ ] 3.2 PO quét một lần bằng app chat công ty hay dùng, và ghi lại trang có mở và lưu được file không (PO báo bản live chạy tốt, chưa nói riêng kết quả với app chat)
