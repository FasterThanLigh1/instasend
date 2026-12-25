## Context

Hiện `Server.disconnect` gọi `Registry.Leave`, nên mất WebSocket là mất room. iOS có thể treo trang khi chuyển app, làm đứt WebSocket mà trang chỉ biết khi quay lại, và có thể xóa trang khỏi bộ nhớ rồi tải lại.

## Goals / Non-Goals

**Goals:**
- Người dùng không phải làm gì để giữ mã.
- Chỉ một kết nối giữ một room tại một thời điểm.

**Non-Goals:**
- Giữ room qua lần khởi động lại của server.
- Vào lại sau khi máy A đã chấp nhận. Lúc đó hai máy nối thẳng, và mất kết nối cần thương lượng WebRTC lại từ đầu.

## Decisions

**1. Giữ room tới khi hết 10 phút, không thêm thời hạn 2 phút.** Room vắng chủ chỉ tốn vài trăm byte và việc tạo room đã bị giới hạn. Thời hạn riêng 2 phút dễ hết khi người dùng đang nhắn tin.

**2. Token 128 bit từ `crypto/rand`,** gửi trong `roomCreated`. Registry tìm room theo token. Không dùng ID và password để vào lại, vì máy B cũng biết chúng và sẽ giành được quyền của máy A.

**3. Giữ `MemberID` của máy A khi vào lại.** Kết nối mới nhận lại `MemberID` cũ, nên phần còn lại của `room` không đổi. Khi một kết nối đóng, server chỉ xử lý nếu đó vẫn là kết nối hiện tại của member. Thiếu kiểm tra này, kết nối cũ đóng muộn sẽ xóa kết nối mới.

**4. Kết nối mới luôn thắng.** iOS có thể để lại một kết nối chết mà server tưởng còn sống. Server gửi `replaced` cho kết nối cũ rồi đóng, và trang nhận `replaced` thì không tự vào lại, nên hai tab không giành nhau liên tục.

**5. Lưu token trong `sessionStorage`,** riêng từng tab, còn sau khi tải lại và mất khi đóng tab. `localStorage` sẽ làm mọi tab dùng chung một mã. Xóa token khi chấp nhận máy B, lấy mã mới, hết hạn hoặc vào room khác.

**6. Khi nào trang vào lại:**
- WebSocket đóng khi đang hiện mã hoặc đang có yêu cầu: thử lại sau 1, 2, 4 rồi mỗi 5 giây.
- Trang hiện trở lại sau khi ẩn ít nhất 5 giây, hoặc khi WebSocket đã đứt: vào lại ngay, không tin WebSocket cũ còn sống. Ẩn ngắn hơn thì giữ kết nối cũ, để chuyển tab nhanh không làm trang nhấp nháy.
- Trang đang ẩn thì không thử lại, mà chờ người dùng quay lại.
- Trong lúc đó mã vẫn hiện, kèm "Đang kết nối lại…", và nút Kết nối bị khóa.
- Sau 1 phút không được thì báo lỗi kèm nút thử lại. Nút này dùng lại token.

**7. `pagehide` không hủy room nữa** khi đang hiện mã, vì tải lại trang cũng gây ra `pagehide`. Khi hai máy đã nối thì vẫn đóng như hiện tại. Hệ quả: đóng tab khi có máy B đang chờ thì máy B không được báo ngay, nên màn hình chờ nói rõ người kia cần mở lại trang và có sẵn nút Hủy.

**8. Message mới:**

| Client gửi | Server gửi |
| --- | --- |
| `rejoinRoom` (token) | `roomRejoined` (roomId, password), kèm `joinRequested` nếu có máy đang chờ |
| `leaveRoom` | `rejoinRejected`, `replaced` |

Trang so password trong `roomRejoined` với password đang nhớ để biết password đã đổi. `rejoinRoom` bị giới hạn 60 lần mỗi phút theo IP bằng `ratelimit` có sẵn.

**9. Giới hạn 100 kết nối mỗi IP** đếm cạnh giới hạn tổng. Mức này rộng vì cả văn phòng có thể chung một IP. Mỗi trang đang mở dùng một kết nối.

## Risks / Trade-offs

- [iOS giữ trang bị treo lâu hoặc không báo WebSocket đã đứt] → Luôn vào lại khi trang hiện trở lại. Phải thử trên iPhone thật, vì trình duyệt trên máy tính không giả lập đúng.
- [Token bị lộ thì người khác chiếm được room chưa ghép] → Token chỉ nằm trong tab và đi qua HTTPS, không ghi vào log, và hết tác dụng sau tối đa 10 phút.
- [Hơn 100 trang mở cùng lúc từ một văn phòng] → Kết nối thứ 101 bị từ chối. Tăng hằng số khi cần.
- [Server khởi động lại vẫn làm mất mã] → Trang báo rõ và hiện mã mới. Người dùng phải gửi lại mã.
