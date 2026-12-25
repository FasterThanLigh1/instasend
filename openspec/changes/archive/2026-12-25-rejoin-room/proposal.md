## Why

Tình huống chính là hai đồng nghiệp gửi mã cho nhau, thường qua app chat. Trên điện thoại, chuyển sang app chat có thể làm mất kết nối tới server, và server đóng room ngay. Mã vừa gửi cho người kia thành vô dụng.

## What Changes

- Mã sống đủ 10 phút dù máy A mất kết nối, chuyển app hoặc tải lại trang. Khi quay lại, trang tự vào lại room và vẫn hiện mã cũ.
- Máy B nhập mã được cả khi máy A đang vắng. Máy A thấy yêu cầu ngay khi quay lại.
- Thêm nút "Lấy mã mới" ở màn hình mã, vì tải lại trang giờ giữ nguyên mã cũ. Mã cũ bị hủy ngay khi bấm.
- Nếu không vào lại được, ví dụ server vừa khởi động lại, trang lấy mã mới và nói rõ mã cũ không dùng được nữa.
- Mỗi IP có tối đa 100 kết nối cùng lúc, để một người không chiếm hết 1.000 kết nối của server.

**Khác với plan:** plan ghi giữ room 2 phút sau khi mất kết nối. Ở đây room giữ tới khi hết 10 phút, để người dùng có đủ thời gian nhắn tin và để không phải thêm một thời hạn thứ hai.

**Chưa làm ở bước này:** nối lại khi hai máy đã kết nối mà bị đứt, tiếp tục file đang gửi dở, máy B vào lại lúc đang chờ (mã đã nhập vẫn còn, chỉ cần bấm Kết nối lại), QR, tiếng Anh.

## Capabilities

### New Capabilities

Không có.

### Modified Capabilities

- `device-pairing`: thêm vào lại room và lấy mã mới, đổi quy tắc hết hạn, thêm giới hạn kết nối theo IP.

## Impact

- `server/room`, `server/signaling`: room tồn tại không cần kết nối của máy A, token vào lại, message mới.
- `web/`: tự kết nối lại, lưu token trong `sessionStorage`, nút "Lấy mã mới".
- `docs/Plan`: đổi quy tắc 2 phút và thứ tự các bước còn lại. Không thêm thư viện.
