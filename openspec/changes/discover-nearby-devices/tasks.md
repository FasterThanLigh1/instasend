## 1. Server (Go)

- [x] 1.1 `signaling`: hàm lấy khóa mạng từ yêu cầu; kèm test cho IPv4, IPv6 /64, địa chỉ nội bộ, thiếu header và header sai
- [x] 1.2 `room`: lưu mạng, loại máy và danh tính máy B; `Rejoin` cập nhật mạng; hàm trả danh sách máy ở gần kèm `revision`; kèm test cho từng điều kiện trong quyết định 3 và thứ tự danh sách
- [x] 1.3 `room`: xin vào không cần password theo thứ tự ở quyết định 7, kể cả hai máy chạm vào nhau; kèm test cho từng nhánh
- [x] 1.4 `signaling`: `deviceType` trong `createRoom`, `joinNearby`, `joinRequested` có `guest`, `guestAccepted`, lý do `deviceGone`; dùng chung giới hạn với nhập mã; kèm test với kết nối thật, gồm loại máy sai và loại máy thiếu
- [x] 1.5 `signaling`: gửi `nearbyDevices` sau mỗi thay đổi ở quyết định 5; kèm test với kết nối thật cho máy vào, máy ra, từ chối, hết hạn, đổi mạng và danh sách trống

## 2. Frontend (TypeScript)

- [x] 2.1 Module nhận loại máy, gồm iPad tự nhận là Mac; kèm test
- [x] 2.2 Hàm định dạng ID có dấu cách, dùng ở mọi chỗ hiện ID; kèm test
- [x] 2.3 `signaling.ts` và `roomSignaling.ts`: kiểu message mới khớp với Go, gửi `deviceType` khi tạo room
- [x] 2.4 `session.ts`: giữ danh sách theo `revision`, chạm để xin vào, xử lý `guestAccepted`, bỏ qua `joinRequested` tới muộn và `notAllowed` khi đang có yêu cầu; kèm test
- [x] 2.5 Component danh sách máy ở gần: trạng thái trống, lỗi, khóa khi đang kết nối lại, tên cho trình đọc màn hình, giữ focus khi máy biến mất
- [x] 2.6 Lời hỏi hiện máy đang xin; màn hình chờ hiện máy kia và ID của mình
- [x] 2.7 Chữ tiếng Việt và tiếng Anh, gồm thông báo cho trình đọc màn hình

## 3. Kiểm tra

- [x] 3.1 Chạy test Go, test frontend, kiểm tra type và build; ghi lại kết quả
- [x] 3.2 Thử trong trình duyệt với nhiều tab: máy vào và ra, chạm rồi chấp nhận, từ chối, hủy, chạm vào nhau, máy thứ ba, ngắt mạng, vào bằng mã và QR như cũ
- [x] 3.3 Xem giao diện ở cỡ điện thoại và máy tính, sáng và tối, hai ngôn ngữ, và dùng chỉ bằng bàn phím
- [x] 3.4 Cập nhật `PRODUCT.md`, `README.md` (gồm `CLIENT_IP_HEADER` bắt buộc khi có proxy), `docs/Plan` (danh sách "Có" và các bước chưa làm), dòng giới thiệu trong `CLAUDE.md`, và Purpose của `openspec/specs/device-pairing/spec.md`
- [x] 3.5 Commit; chỉ push khi PO đồng ý

## 4. Thử thật

- [ ] 4.1 PO thử trên bản Render với iPhone và MacBook cùng Wi-Fi văn phòng: hai máy thấy nhau, chạm, chấp nhận, gửi file cả hai chiều
- [ ] 4.2 PO thử hai người chạm vào nhau cùng lúc
- [ ] 4.3 PO đóng trang trên một máy và thấy máy đó biến mất khỏi danh sách của máy kia
