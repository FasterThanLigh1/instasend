# device-pairing Specification

## Purpose
Cho hai máy trong cùng Wi-Fi tìm thấy nhau bằng ID và password dùng một lần, rồi nối thẳng với nhau mà không cần tài khoản.
## Requirements
### Requirement: Cấp ID và password khi mở web
Hệ thống SHALL cấp cho mỗi trang vừa mở một ID gồm 6 chữ số và một password ngẫu nhiên gồm 6 ký tự không dễ nhầm. ID SHALL không trùng với room đang mở.

#### Scenario: Mở web
- **WHEN** người dùng mở trang web
- **THEN** trang hiện ID và password, và cho phép chọn để sao chép

#### Scenario: Không kết nối được server
- **WHEN** trang không kết nối được tới server
- **THEN** trang báo lỗi và cho người dùng thử lại

### Requirement: Vào room bằng ID và password
Hệ thống SHALL chỉ chuyển yêu cầu vào room khi ID và password đều đúng. Server MUST kiểm tra mọi message từ client.

#### Scenario: Nhập đúng
- **WHEN** máy B nhập đúng ID và password của máy A
- **THEN** máy A thấy yêu cầu kết nối, và máy B thấy trạng thái đang chờ chấp nhận

#### Scenario: Nhập sai
- **WHEN** máy B nhập ID không tồn tại hoặc password sai
- **THEN** máy B thấy cùng một thông báo lỗi cho cả hai trường hợp, và nội dung đã nhập được giữ nguyên

#### Scenario: Room đã có người
- **WHEN** một máy thứ ba nhập đúng ID và password của room đã có máy B hoặc đang chờ chấp nhận máy B
- **THEN** máy thứ ba bị từ chối, và hai máy đầu không bị ảnh hưởng

#### Scenario: Message không hợp lệ
- **WHEN** một client gửi message sai định dạng hoặc không đúng lượt
- **THEN** server chỉ báo lỗi hoặc ngắt client đó, và các room khác vẫn hoạt động

### Requirement: Máy A chấp nhận trước khi kết nối
Hệ thống MUST NOT trao đổi thông tin kết nối giữa hai máy trước khi máy A chấp nhận.

#### Scenario: Chấp nhận
- **WHEN** máy A bấm chấp nhận
- **THEN** hai máy nối thẳng với nhau, và cả hai thấy trạng thái đã kết nối

#### Scenario: Từ chối
- **WHEN** máy A bấm từ chối
- **THEN** máy B thấy thông báo bị từ chối, và room của máy A vẫn nhận được yêu cầu khác

### Requirement: Báo khi không nối được hoặc mất kết nối
Hệ thống SHALL báo cho người dùng khi hai máy không nối thẳng được trong 15 giây, hoặc khi kết nối bị mất, kèm cách xử lý.

#### Scenario: Không nối thẳng được
- **WHEN** đã chấp nhận nhưng sau 15 giây hai máy chưa nối được
- **THEN** cả hai máy thấy lỗi, kèm gợi ý kiểm tra cùng Wi-Fi và quyền truy cập mạng cục bộ

#### Scenario: Máy kia rời đi
- **WHEN** một máy đóng trang hoặc mất kết nối WebRTC
- **THEN** máy còn lại thấy thông báo mất kết nối, và có thể lấy mã mới

#### Scenario: Mất signaling sau khi đã nối
- **WHEN** kết nối tới server bị mất nhưng hai máy vẫn nối thẳng với nhau
- **THEN** hai máy vẫn gửi file được

