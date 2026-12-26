## Context

Trình duyệt không cho trang web quét mạng nội bộ, nên chỉ server mới biết ai cùng mạng. Hiện `clientIP` đã có IP của từng kết nối nhưng chỉ dùng để giới hạn số yêu cầu. Mỗi trang đang hiện mã là chủ của một room, và `Registry.Join` đóng room riêng của máy B khi máy B vào room khác. Mỗi kết nối chạy trong một goroutine riêng, nên hai message gửi cho cùng một máy không chắc tới đúng thứ tự.

Động lực và phạm vi: xem `proposal.md`.

## Goals / Non-Goals

**Goals:**
- Tình huống chính chạy trơn tru: hai người, cùng Wi-Fi, cùng subnet.
- Dùng lại room, bước chấp nhận và WebRTC đang có. Chạm chỉ là một cách khác để xin vào room.

**Non-Goals:**
- Tìm máy không mở Instasend.
- Xác minh danh tính. Loại máy và ID chỉ giúp hai người nhận ra máy của nhau.
- Kiểm tra trước hai máy có nối thẳng được hay không.

## Decisions

**1. Nhóm theo IP công cộng mà server thấy.** Đây là cách PairDrop dùng. Phương án khác là để trang gửi IP nội bộ lấy từ WebRTC, nhưng trình duyệt giấu nó sau tên mDNS và client có thể gửi giá trị giả.

**2. Khóa mạng tách khỏi khóa giới hạn yêu cầu.** Khóa mạng lấy từ cùng giá trị với `clientIP`, với hai điểm khác:
- Địa chỉ private, loopback và link-local dùng chung một nhóm "nội bộ", để hai máy thấy nhau khi server chạy ngay trong Wi-Fi đó.
- Nếu đã cấu hình `CLIENT_IP_HEADER` mà yêu cầu thiếu header hoặc header không phải IP, máy đó không có mạng: không nằm trong danh sách nào và nhận danh sách trống. Dùng `RemoteAddr` ở đây sẽ gom mọi người đi qua proxy vào một nhóm.

**3. Room giữ mạng và loại máy của chủ.** `Create` nhận hai giá trị này, và `Rejoin` cập nhật mạng vì điện thoại có thể quay lại từ mạng khác. Một máy nằm trong danh sách khi có mạng, chủ đang có mặt, và room chưa có máy B. Danh sách xếp theo giờ tạo room, nên máy mới được thêm ở cuối và các dòng không nhảy chỗ khi người dùng sắp chạm.

**4. Trang tự nhận loại máy,** gửi một trong các giá trị `iphone`, `ipad`, `android`, `mac`, `windows`, `linux`, `other`. Server chỉ nhận các giá trị này, nên không ai đưa được chữ tùy ý lên màn hình máy khác. Thiếu giá trị thì tính là `other`, để trang cũ còn mở vẫn chạy sau khi deploy. iPadOS tự nhận là Mac, nên phải xét thêm số điểm chạm.

**5. Gửi cả danh sách mỗi khi có thay đổi,** không gửi từng phần thêm và bớt. Một mạng có tối đa 100 máy nên danh sách nhỏ, và trang không phải tự ghép trạng thái. Server gửi cho mọi máy đang nằm trong danh sách của mạng đó sau khi tạo room, vào lại, xin vào, từ chối, rời đi, mất kết nối và hết hạn. Khi một máy đổi mạng, cả mạng cũ và mạng mới đều được cập nhật. Mỗi máy nhận trong một goroutine riêng, để một máy chậm không giữ các máy khác.

**6. Mỗi danh sách có số `revision` tăng dần,** lấy trong cùng lần khóa mutex với lúc đọc danh sách. Trang bỏ qua danh sách có `revision` nhỏ hơn cái đang hiện, vì danh sách cũ có thể tới sau. Trang quên `revision` khi mở kết nối mới, vì server có thể đã khởi động lại. Phương án khác là một hàng đợi gửi cho mỗi kết nối, nhưng phải đổi cách gửi của cả server.

**7. `joinNearby` là một hành động riêng của `Registry`,** không phải `Join` với password trống. Máy B phải có room riêng còn trống, vì mạng, ID và loại máy của nó lấy từ đó. Server xử lý theo thứ tự:
1. ID được chạm là của máy đang chờ trong room của chính người chạm: chấp nhận máy đó (quyết định 9).
2. Room của người chạm đang có máy khác chờ: `notAllowed`.
3. Không có room đó, khác mạng, chủ vắng mặt, hoặc là chính mình: `deviceGone`. Dùng chung một lỗi để không lộ máy ở mạng khác.
4. Room đã có máy B: `roomFull`.
5. Còn lại: vào chờ như `Join`.

Bước này dùng chung giới hạn 30 lần mỗi phút với nhập mã. Không áp dụng việc chặn vì sai password, vì không có password để dò.

**8. Danh tính máy B được chép vào room của máy A** trước khi room riêng của máy B đóng, cho cả `Join` và `joinNearby`. `joinRequested` mang theo danh tính này, kể cả khi gửi lại sau lúc máy A vào lại. Máy B không có room riêng thì `guest` để trống và trang dùng lời hỏi chung.

**9. Chạm vào nhau được xử lý ở server.** Mutex của `Registry` xếp hai lần chạm theo thứ tự: lần đầu là xin vào, lần sau thấy máy kia đã chờ sẵn nên chấp nhận luôn. Cả hai người đều đã chọn nhau, nên bước chấp nhận vẫn được tôn trọng. Server gửi `joinAccepted` cho máy B trước, rồi `guestAccepted` cho máy A. Khi nhận `guestAccepted`, trang của máy A chạy cùng đoạn code như sau khi bấm Chấp nhận, chỉ không gửi `acceptGuest`. `joinRequested` tới muộn, khi trang đã bắt đầu nối, thì bị bỏ qua.

**10. Message mới và message đổi:**

| Client gửi | Server gửi |
| --- | --- |
| `createRoom` (thêm deviceType) | `nearbyDevices` (revision, devices: roomId, deviceType) |
| `joinNearby` (roomId) | `joinRequested` (thêm guest: roomId, deviceType) |
| | `guestAccepted` |
| | `joinRejected` (thêm lý do `deviceGone`) |

Danh sách trống vẫn phải có trong JSON, nên `devices` dùng `omitzero` thay cho `omitempty`.

**11. Giao diện.**
- Trên màn hình rộng, danh sách nằm ở cột phải, phía trên form nhập mã. Trên điện thoại, danh sách nằm đầu trang, trước mã QR, để thấy ngay mà không phải cuộn. Mỗi máy là một nút `outline`, để nút Kết nối của form vẫn là hành động chính duy nhất.
- Lỗi khi chạm hiện ở danh sách, lỗi khi nhập mã vẫn ở form.
- Khi `notAllowed` tới sau lúc chạm mà trang đang hiện yêu cầu của máy khác, trang bỏ qua lỗi, vì yêu cầu đó đã giải thích chuyện gì xảy ra.
- Một hàm duy nhất định dạng ID thành "731 204", dùng cho mã của mình, danh sách, lời hỏi và màn hình chờ. Ô nhập đã bỏ khoảng trắng nên dán ID có dấu cách vẫn được.

## Risks / Trade-offs

- [Cùng IP công cộng nhưng khác subnet, hoặc Wi-Fi khách chặn các máy thấy nhau] → Máy vẫn hiện trong danh sách nhưng không nối được. Sau 15 giây trang báo lỗi kèm gợi ý như hiện tại.
- [Khách dùng Wi-Fi có chung IP với văn phòng thấy được các máy] → Họ chỉ thấy loại máy và ID, và chủ máy phải chấp nhận.
- [Người khác giả loại máy để được chấp nhận] → Lời hỏi hiện ID, và màn hình chờ hiện ID của chính máy đó để hai người so.
- [Nhiều máy cùng loại khó phân biệt] → So ID. Tên tự đặt để bước sau.
- [Điện thoại ngủ mà không đóng WebSocket vẫn nằm trong danh sách] → Tối đa tới khi mã hết hạn 10 phút. Màn hình chờ có nút Hủy.
- [Bị từ chối rồi xin lại liên tục] → Chỉ có giới hạn 30 lần mỗi phút theo IP. Thêm chặn theo máy nếu xảy ra thật.
- [Văn phòng đông người chạm giới hạn 100 kết nối và 30 lần tạo room mỗi phút của một IP] → Chấp nhận ở bước này, tăng hằng số khi cần.
- [VPN hoặc 4G làm máy không thấy nhau] → QR và mã vẫn dùng được, và nằm ngay cạnh danh sách.
- [Chạy sau proxy mà không cấu hình `CLIENT_IP_HEADER`] → Mọi người thấy nhau, vì server chỉ thấy IP của proxy. README phải ghi rõ biến này là bắt buộc khi có proxy.
