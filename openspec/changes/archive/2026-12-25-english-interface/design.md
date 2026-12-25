## Context

Chữ hiện nằm ở ba chỗ: `texts.ts`, thẳng trong template của các component, và trong `server/signaling/server.go`. Server đã gửi kèm `reason` hoặc `code` cho mọi lỗi. `App.vue` lưu lỗi dưới dạng câu đã dựng sẵn, nên câu đó không đổi được theo ngôn ngữ.

## Goals / Non-Goals

**Goals:**
- Thiếu một câu ở một ngôn ngữ thì kiểm tra type báo lỗi.
- Phần kết nối và truyền file không biết gì về ngôn ngữ.

**Non-Goals:**
- Cơ chế cho nhiều ngôn ngữ hơn, số nhiều, hay tải riêng từng ngôn ngữ.

## Decisions

**1. Không dùng thư viện i18n.** Có khoảng 50 câu và hai ngôn ngữ. Một object cho mỗi ngôn ngữ là đủ, và object tiếng Anh phải có cùng type với object tiếng Việt. `vue-i18n` thêm một dependency và một cú pháp riêng mà không giải quyết thêm việc gì ở đây.

**2. Server chỉ gửi mã, bỏ trường `message`.** Phương án khác là client báo ngôn ngữ cho server, nhưng khi đó câu chữ nằm ở hai nơi và lỗi đang hiện không đổi được khi đổi ngôn ngữ. Nếu trang gặp mã lạ, nó hiện câu của `serverError`.

**3. `App.vue` lưu lý do, không lưu câu.** Lỗi, thông báo và lý do kết thúc được lưu dưới dạng mã. Template dựng câu từ mã và ngôn ngữ hiện tại, nên đổi ngôn ngữ thì mọi câu đổi theo.

**4. Một module giữ ngôn ngữ hiện tại.** Module này chọn ngôn ngữ ban đầu, lưu lựa chọn vào `localStorage`, và cập nhật thuộc tính `lang` của trang trước khi vẽ giao diện. Dùng `localStorage` thay vì `sessionStorage` vì lựa chọn phải còn sau khi đóng tab. Chỉ lưu khi người dùng bấm nút, để người chưa chọn vẫn theo trình duyệt.

**5. Một nút cạnh tên Instasend, ghi tên ngôn ngữ kia bằng chính ngôn ngữ đó.** Người không đọc được ngôn ngữ đang hiện vẫn nhận ra nút. Không dùng cờ, vì cờ chỉ quốc gia chứ không chỉ ngôn ngữ. Nút khai `lang` riêng để trình đọc màn hình đọc đúng.

**6. Câu tiếng Việt giữ nguyên.** Câu tiếng Anh như sau:

| Tiếng Việt | English |
| --- | --- |
| Đang lấy mã… | Getting a code… |
| Mã của máy này | This device's code |
| ID / Password | ID / Password |
| Mã QR của máy này | This device's QR code |
| Quét bằng app Camera trên điện thoại kia. | Scan with the Camera app on the other phone. |
| Lấy mã mới | Get a new code |
| Đang kết nối lại… | Reconnecting… |
| Nhập mã của máy kia | Enter the other device's code |
| Kết nối / Hủy | Connect / Cancel |
| Đang chờ máy kia chấp nhận. Người kia cần mở trang Instasend để chấp nhận. | Waiting for the other device to accept. The other person needs to have Instasend open. |
| Một máy muốn kết nối | A device wants to connect |
| Chấp nhận / Từ chối | Accept / Decline |
| Đang nối hai máy… | Connecting the two devices… |
| Thử lại | Try again |
| Giữ màn hình sáng để không mất kết nối. | Keep the screen on so the connection isn't lost. |
| Gửi file / Đã kết nối / Chọn file | Send a file / Connected / Choose a file |
| Tiến độ gửi / Tiến độ nhận | Sending progress / Receiving progress |
| Nhận file | Receive a file |
| Nhận / Không nhận | Receive / Don't receive |
| File chờ lưu | Files to save |
| Tải về / Đã lưu | Download / I've saved it |
| Tải về {tên} | Download {name} |
| Đã lưu {tên}, xóa khỏi trang | I've saved {name}, remove it from the page |
| Đang chờ máy kia đồng ý | Waiting for the other device to agree |
| Đang gửi / Đang nhận {n}% | Sending / Receiving {n}% |
| Đã gửi xong / Đã nhận xong | Sent / Received |
| Máy kia muốn gửi file này | The other device wants to send this file |

| Lỗi và thông báo | English |
| --- | --- |
| Không kết nối được tới server… | Can't reach the server. Check that it is running and that this device has Wi-Fi. |
| Mã này đang được dùng ở tab khác… | This code is being used in another tab. Get a new code to use this tab. |
| Mã đã hết hạn… | The code expired because no device connected. Get a new code to continue. |
| Máy kia đã rời đi… | The other device left. Get a new code to connect again. |
| Hai máy không nối được với nhau… | The two devices couldn't connect. Check that both use the same Wi-Fi, not guest Wi-Fi, and that the browser is allowed to access the local network. |
| Đã mất kết nối với máy kia… | The connection to the other device was lost. Keep this page open on both devices, then get a new code. |
| Password đã đổi… | The password changed because someone entered it wrong too many times. Use the new password above. |
| Mã cũ không còn dùng được… | The old code no longer works. Send the new code above to the other person. |
| ID hoặc password không đúng… | The ID or password is wrong. Check the code on the other device. |
| Đã nhập sai quá nhiều lần… | Too many wrong tries. Ask the other person to press Get a new code, then enter that code. |
| Máy kia đang kết nối với máy khác… | The other device is connected to another device. Get a new code on that device. |
| Máy kia đã từ chối kết nối. | The other device declined the connection. |
| Trang web gửi dữ liệu không hợp lệ… | The page sent something the server didn't understand. Reload the page. |
| Thao tác này không còn dùng được… | This no longer works. Get a new code and try again. |
| Có quá nhiều yêu cầu từ mạng này… | Too many requests from this network. Try again in a minute. |
| Server gặp lỗi… | The server had a problem. Try again in a few minutes. |
| File lớn hơn 100 MB… | The file is larger than 100 MB. Choose a smaller file. |
| Máy kia không nhận file này. | The other device didn't accept this file. |
| Máy kia còn file chưa lưu… | The other device has unsaved files and not enough room. Save them there, then send again. |
| Không đọc được file… | Can't read the file. Check that it is still on this device, then choose it again. |
| Máy kia nhận bị lỗi… | The other device had a problem receiving the file. Send it again. |
| Mất kết nối, file chưa gửi xong. | Connection lost. The file was not fully sent. |
| Không đủ chỗ để nhận… | Not enough room to receive this file. Save the files below, press I've saved it, then ask the other person to send it again. |
| File nhận bị lỗi… | The received file is damaged. Ask the other person to send it again. |
| Máy kia ngừng gửi, file chưa nhận xong. | The other device stopped sending. The file was not fully received. |
| Mất kết nối, file chưa nhận xong. | Connection lost. The file was not fully received. |

## Risks / Trade-offs

- [Trang cũ đang mở lúc deploy sẽ không thấy câu lỗi, vì server mới không gửi `message`] → Chỉ ảnh hưởng tab mở từ trước. Tải lại trang là hết.
- [Người Việt dùng điện thoại cài tiếng Anh sẽ thấy tiếng Anh lần đầu] → Nút "Tiếng Việt" ở đầu trang, và trang nhớ lựa chọn.
- [Câu tiếng Anh dài hơn làm vỡ bố cục trên điện thoại] → Xem từng màn hình ở cỡ điện thoại bằng cả hai ngôn ngữ.
