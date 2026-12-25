## Context

Server là một tiến trình Go giữ room trong RAM. Render chạy nó sau proxy: HTTPS kết thúc ở proxy, app nhận HTTP trên cổng `PORT` và không thấy trực tiếp IP của người dùng. Bản miễn phí ngủ sau 15 phút không có traffic đến và có thể khởi động lại bất cứ lúc nào.

## Goals / Non-Goals

**Goals:**
- Cùng một image chạy được trên Render và trên server công ty sau này.
- Chống dò mã vẫn có tác dụng khi IP bị giả.

**Non-Goals:**
- Chạy nhiều instance hoặc giữ room qua lần khởi động lại.

## Decisions

**1. Render, một instance, khu vực Singapore.** Vercel ngắt WebSocket sau 5 phút ở gói miễn phí và không bảo đảm hai máy gặp cùng instance. Netlify chỉ chạy WebSocket bằng Node.js. Khu vực của service không đổi được sau khi tạo, nên phải chọn đúng từ đầu.

**2. Dùng `Dockerfile` nhiều tầng ở gốc repo:** Node build frontend, Go build server, image cuối chỉ có binary và chạy bằng user thường. Cách build riêng của Render gắn chặt với Render và cần cả Node lẫn Go. Bỏ Caddy và Docker Compose, vì Render đã lo HTTPS.

**3. Cấu hình bằng hai biến môi trường:**
- `PORT`: mặc định 8080.
- `CLIENT_IP_HEADER`: tên header chứa IP thật. Để trống thì dùng địa chỉ kết nối trực tiếp, đúng khi chạy ở nhà.

Không dùng `X-Forwarded-For`: người dùng Render phản ánh proxy giữ nguyên giá trị do client tự gửi, nên giả được. Dự kiến dùng `CF-Connecting-IP`. Tài liệu Render không nói rõ header này, nên phải thử giả nó trên bản đã deploy trước khi tin.

**4. Hai lớp chống dò mã.** Lớp theo IP chặn một người phá room. Lớp đổi password sau 20 lần sai không phụ thuộc IP, nên vẫn chạy khi IP bị giả. Password có khoảng 1 tỷ khả năng, và máy A vẫn phải chấp nhận.

Bộ đếm lần sai nằm trong `room`, mất theo room. Đổi password đồng thời xóa bộ đếm tổng, nhưng giữ danh sách IP bị chặn.

**5. Giới hạn theo IP dùng bộ đếm mỗi phút** trong package `ratelimit` nhỏ, xóa hết khi sang phút mới. `golang.org/x/time/rate` mịn hơn, nhưng thêm thư viện và vẫn phải tự dọn map.

**6. Hết hạn bằng một vòng quét mỗi 30 giây.** Server gửi `roomExpired` rồi đóng kết nối, nên trang bỏ quên không giữ server thức. Mã có thể sống tối đa 10 phút 30 giây.

**7. Message mới:** `passwordChanged` (password) và `roomExpired`; lý do mới cho `joinRejected`: `blocked`; mã lỗi mới: `rateLimited`.

**8. Wake Lock** nằm trong module TypeScript riêng, xin khi vào trạng thái đã kết nối, xin lại ở `visibilitychange`, nhả khi kết thúc. Không chỉ giữ lúc truyền, vì màn hình tắt giữa hai lần gửi cũng làm mất kết nối.

**9. Thêm header `Strict-Transport-Security`.** Trình duyệt bỏ qua header này khi nhận qua HTTP, nên không ảnh hưởng lúc chạy ở nhà.

## Risks / Trade-offs

- [Chrome có thể chặn hoặc hỏi quyền khi trang trên Internet nối vào mạng nội bộ qua WebRTC] → Thử MacBook với iPhone ngay sau deploy đầu tiên. Nếu hộp hỏi quyền làm quá 15 giây thì tính lại cách đếm giờ, và hỏi PO.
- [`CF-Connecting-IP` không có hoặc giả được] → Nếu mọi người bị tính chung một IP, giới hạn 30 lần mỗi phút sẽ chặn nhầm. Kiểm tra trên bản deploy; nếu không tin được thì dựa vào lớp đổi password và hỏi PO.
- [Render ngủ, lần mở đầu chờ khoảng 1 phút] → Chấp nhận khi thử. Lên gói trả phí khi cả công ty dùng.
- [Render khởi động lại làm mất mã chưa ghép] → Trang báo lỗi và cho lấy mã mới. Hai máy đã nối thẳng không bị ảnh hưởng.
- [Signaling chạy trên máy chủ của bên thứ ba] → Trước khi gửi danh bạ thật, công ty cần chấp nhận điều này, hoặc chuyển image sang server công ty.

## Migration Plan

1. PO nối repo GitHub với Render bằng `render.yaml`.
2. Deploy, kiểm tra header IP, rồi thử trên MacBook và iPhone.
3. Quay lại: chọn bản deploy trước trong Render, hoặc chạy lại trên MacBook như bước 1.
