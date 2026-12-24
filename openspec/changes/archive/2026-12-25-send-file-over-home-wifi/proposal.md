## Why

Cần một tool nội bộ đơn giản để gửi report và danh bạ giữa hai máy. Trước khi hoàn thiện, phải chứng minh phần cốt lõi chạy được: MacBook và iPhone gửi file cho nhau, cả hai chiều, qua cùng Wi-Fi ở nhà.

## What Changes

- Server Go chạy trên MacBook, phục vụ trang web và signaling qua WebSocket.
- Mở web là có ID 6 số và password. Máy kia nhập vào, máy đầu chấp nhận, hai máy nối thẳng bằng WebRTC.
- Mỗi máy gửi được từng file cho máy kia. Bên nhận phải đồng ý trước, thấy tiến độ, rồi tải về.
- Tổng file bên nhận đang giữ tối đa 100 MB, nằm trong RAM. Gửi một file 100 MB sang iPhone chính là phép thử RAM, không cần trang thử riêng.
- Gửi theo chunk và backpressure được đưa từ bước 3 lên bước này, vì thiếu chúng thì không thử được 100 MB.

**Chưa làm ở bước này:** QR, chọn nhiều file một lần, nút hủy giữa chừng, HTTPS, Wake Lock, vào lại room, hết hạn 10 phút, rate limit và chặn nhập sai, Docker, khác subnet, VPN, 4G.

Vì chưa có HTTPS và chống dò password, bước này chỉ dùng ở Wi-Fi nhà với file giả.

## Capabilities

### New Capabilities

- `device-pairing`: tạo room, nhập ID và password, chấp nhận, và nối thẳng hai máy.
- `file-transfer`: đề nghị gửi, đồng ý, truyền, tải về và giải phóng file.

### Modified Capabilities

Không có.

## Impact

- Code mới trong `/server` (Go) và `/web` (Vue 3, TypeScript, Vite). Chưa có `/deploy`.
- Dependency Go mới: `github.com/coder/websocket`, vì thư viện chuẩn không có WebSocket.
- Dependency frontend: Vue, Vite, TypeScript, `vue-tsc`, Vitest.
- `docs/Plan`: chuyển chunk và backpressure từ bước 3 sang bước 1.
