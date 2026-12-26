## Why

Hai người ngồi cạnh nhau, cùng Wi-Fi, vẫn phải đọc mã hoặc quét QR để nối hai máy. Nếu cả hai đang mở Instasend thì server đã biết họ cùng mạng, nên chỉ cần chạm vào tên máy kia là đủ.

## What Changes

- Trang hiện danh sách "Thiết bị ở gần": các máy đang mở Instasend trên cùng mạng, gồm loại máy và ID. Danh sách tự cập nhật khi có máy vào hoặc ra.
- Chạm vào một máy để xin kết nối, không cần password. Máy kia vẫn phải chấp nhận.
- Lời hỏi ở máy A hiện rõ ai đang xin, ví dụ "iPhone · 731 204 muốn kết nối". Màn hình chờ ở máy B hiện máy đang chờ và ID của chính nó, để hai người so với nhau.
- Khi hai người cùng chạm vào nhau, lần chạm thứ hai tính là chấp nhận.
- QR, ID và password giữ nguyên, dùng khi máy kia không hiện trong danh sách. ID được hiện có dấu cách ở mọi chỗ, ví dụ "731 204".

**Chưa làm ở bước này:** đặt tên cho máy, giữ máy trong danh sách sau khi mã hết hạn 10 phút (bước kế tiếp), tăng giới hạn cho văn phòng đông người, khác subnet, Wi-Fi khách, TURN.

## Capabilities

### New Capabilities

- `nearby-devices`: danh sách máy cùng mạng, chạm để xin kết nối, và hai máy chạm vào nhau.

### Modified Capabilities

- `device-pairing`: yêu cầu vào room không còn luôn cần password, lời hỏi chấp nhận hiện máy đang xin, và lần chạm tính chung giới hạn với lần nhập mã.

## Impact

- `server/room`, `server/signaling`: room biết mạng và loại máy của chủ, message mới, gửi danh sách khi có thay đổi. Vẫn chỉ giữ trong bộ nhớ.
- `web/`: danh sách máy ở gần, nhận biết loại máy, lời hỏi và màn hình chờ mới, chữ tiếng Việt và tiếng Anh.
- WebRTC và gửi file không đổi. Không thêm thư viện hay quyền trình duyệt.
- Khi chạy sau proxy, `CLIENT_IP_HEADER` trở thành bắt buộc để danh sách hoạt động. Render đã có sẵn.
- Tài liệu: `PRODUCT.md`, `README.md`, `docs/Plan`, dòng giới thiệu trong `CLAUDE.md`.
