## Context

Repo chưa có code. Môi trường thử là MacBook này (chạy server và trình duyệt) và iPhone, mở `http://<IP của MacBook>:8080`. Trang HTTP qua IP không phải secure context: WebRTC và WebSocket dùng được, còn Wake Lock, OPFS và `crypto.randomUUID` thì không. Lý do và phạm vi: xem `proposal.md`.

## Goals / Non-Goals

**Goals:**
- Phần kết nối và gửi file dùng lại được ở các bước sau.
- Logic quan trọng test được mà không cần trình duyệt hay kết nối thật.

**Non-Goals:**
- Hoàn thiện giao diện.
- Tối ưu tốc độ.

## Decisions

**1. Cấu trúc**

```
server/main.go        khởi động, HTTP, header CSP
server/room/          room, password, trạng thái; không biết WebSocket
server/signaling/     dịch message WebSocket sang room
server/webui/         go:embed bản build frontend
web/src/signaling.ts  mọi message signaling, khớp struct Go
web/src/transfer/     gửi và nhận file, không dùng Vue
web/src/peer.ts       RTCPeerConnection và hai DataChannel
web/src/App.vue       giao diện
```

`go:embed` không đọc được thư mục ngoài package, nên Vite build thẳng vào `server/webui/dist`. Một file `.gitkeep` trong `web/public` giúp thư mục này luôn tồn tại để Go biên dịch được.

**2. WebSocket dùng `github.com/coder/websocket`.** Thư viện chuẩn không có WebSocket. Thư viện này nhỏ, dùng `context`, mặc định chặn khác origin và giới hạn kích thước message. Phương án khác là `gorilla/websocket`, API cũ hơn và phải tự lo nhiều hơn.

**3. Mỗi trang vừa mở đều tạo room.** Máy nào nhập mã của máy kia thì thành máy B, và room của chính nó bị đóng. Người dùng không phải chọn vai trò. Room mất khi WebSocket của máy A đóng, trừ khi hai máy đã nối thẳng: lúc đó client bỏ qua việc mất signaling.

**4. Message signaling** là JSON có trường `type`:

| Client gửi | Server gửi |
| --- | --- |
| `createRoom` | `roomCreated` (roomId, password) |
| `joinRoom` (roomId, password) | `joinRequested`, `joinRejected` |
| `acceptGuest`, `rejectGuest` | `joinAccepted` |
| `signal` (offer, answer, ICE candidate) | `signal`, `peerLeft`, `error` (code, message) |

Server chỉ chuyển `signal` sau khi máy A chấp nhận. Sau đó máy A tạo offer. Password sinh bằng `crypto/rand` và so sánh theo thời gian cố định.

**5. Không dùng STUN hay TURN** (`iceServers` rỗng). Hai máy cùng Wi-Fi nối bằng địa chỉ nội bộ.

**6. Hai DataChannel, mỗi chiều một kênh.** Cả hai tạo sẵn với `negotiated: true`, id 0 cho A sang B, id 1 cho B sang A. Mỗi kênh chỉ có một file đang xử lý, nên chunk nhị phân không cần mang ID và hai máy gửi cùng lúc không đụng nhau. Phương án một kênh chung phải gắn ID vào từng chunk hoặc xử lý trường hợp hai bên cùng đề nghị.

Trên mỗi kênh: `fileOffer` (name, size), `fileAccepted` hoặc `fileRejected` (reason), các chunk nhị phân, rồi `fileReceived`. Bên gửi báo `fileAborted` nếu không đọc tiếp được file; bên nhận báo `fileFailed` nếu dữ liệu sai.

**7. Chunk 64 KB và backpressure.** Đọc bằng `file.slice().arrayBuffer()`. Dừng khi `bufferedAmount` vượt 1 MB, tiếp tục ở sự kiện `bufferedamountlow` với ngưỡng 256 KB. Khi đang chờ mà kênh đóng thì phải thoát chờ và báo lỗi.

**8. Bên nhận ghép `Blob` với type cố định `application/octet-stream`.** Type do máy kia khai không đáng tin: một file HTML mở bằng blob URL sẽ chạy trong origin của app. Vì vậy metadata không gửi type, hệ điều hành nhận loại file qua phần đuôi tên.

**9. CSP:** `default-src 'self'`, không script inline.

**10. Giao diện tiếng Việt**, một màn hình, dùng CSS thuần với biến màu chung.

## Risks / Trade-offs

- [Ghép `Blob` có thể tạm chiếm khoảng gấp đôi dung lượng file, iPhone tải lại trang] → Thử file 100 MB trên iPhone thật. Nếu lỗi thì giảm giới hạn hoặc chuyển sang OPFS, và hỏi PO.
- [iPhone không lưu đúng loại file khi type là `application/octet-stream`] → Thử PDF, XLSX, CSV và VCF. Nếu lỗi thì suy type từ danh sách đuôi file an toàn.
- [Safari hiểu `connect-src 'self'` không gồm `ws:`] → Thử trên iPhone. Nếu lỗi thì thêm đúng địa chỉ WebSocket của host vào CSP.
- [macOS hoặc iOS chặn mạng cục bộ, router bật client isolation] → Thông báo lỗi nêu cách kiểm tra.
- [iPhone khóa màn hình làm đứt kết nối, HTTP không có Wake Lock] → Khi thử thì giữ màn hình sáng. Wake Lock đến ở bước 2.
- [HTTP để lộ password trên Wi-Fi, chưa chặn dò password] → Chỉ dùng ở nhà với file giả, xử lý ở bước 2 và 4.
