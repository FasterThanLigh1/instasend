## 1. Server (Go)

- [x] 1.1 `room`: tạo token, đánh dấu máy A vắng mặt, vào lại bằng token, hủy room chủ động; kèm test cho token sai và máy B vào khi máy A vắng
- [x] 1.2 `room`: quy tắc hết hạn mới, kể cả khi máy A vắng và có máy đang chờ; kèm test với đồng hồ giả
- [x] 1.3 `signaling`: `rejoinRoom`, `leaveRoom`, `roomRejoined`, `rejoinRejected`, `replaced`; kết nối cũ đóng muộn không ảnh hưởng kết nối mới; kèm test với kết nối thật
- [x] 1.4 `signaling`: tối đa 100 kết nối mỗi IP, giới hạn `rejoinRoom`; kèm test

## 2. Frontend (TypeScript)

- [x] 2.1 Viết phần tự vào lại trong module riêng, ngoài Vue: thử lại có chờ, vào lại khi trang hiện trở lại, dừng khi nhận `replaced`; kèm test với đồng hồ giả
- [x] 2.2 Lưu và xóa token trong `sessionStorage`; vẫn chạy khi trình duyệt không cho lưu
- [x] 2.3 Giao diện: "Đang kết nối lại…", nút "Lấy mã mới", báo mã cũ không dùng được, mã đang dùng ở tab khác, lời nhắc ở màn hình chờ, sửa lời hướng dẫn khi bị chặn

## 3. Kiểm tra

- [x] 3.1 Chạy test Go, test frontend, kiểm tra type và build; ghi lại kết quả
- [x] 3.2 Thử trong trình duyệt: tải lại trang, ngắt mạng, server khởi động lại, hai tab cùng mã, máy B nhập mã khi máy A vắng
- [x] 3.3 Cập nhật `docs/Plan`: quy tắc giữ room và thứ tự vào lại room, QR, tiếng Anh, nhiều file
- [x] 3.4 Commit; chỉ push khi PO đồng ý

## 4. Thử thật

- [ ] 4.1 PO thử trên bản Render: iPhone hiện mã, chuyển sang app chat ít nhất 2 phút, MacBook nhập mã trong lúc đó, rồi quay lại iPhone và chấp nhận
- [ ] 4.2 PO khóa màn hình iPhone khi đang hiện mã, mở lại sau 1 phút, mã vẫn như cũ
