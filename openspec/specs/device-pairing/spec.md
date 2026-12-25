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

### Requirement: Chống dò mã
Server SHALL chặn một IP khỏi một room sau 5 lần nhập sai password ở room đó. Server SHALL đổi password của room sau tổng cộng 20 lần sai từ mọi IP. Room MUST NOT bị đóng vì có người nhập sai.

#### Scenario: Một IP nhập sai nhiều lần
- **WHEN** một IP nhập sai password của một room lần thứ 5
- **THEN** các lần nhập sau từ IP đó vào room đó đều bị từ chối, kể cả khi đúng password, và người dùng thấy cách xử lý

#### Scenario: Room khác không bị ảnh hưởng
- **WHEN** một IP bị chặn khỏi một room
- **THEN** IP đó vẫn vào được room khác khi nhập đúng mã

#### Scenario: Nhiều IP cùng dò một room
- **WHEN** một room bị nhập sai tổng cộng 20 lần
- **THEN** room có password mới, password cũ không dùng được nữa, và máy A thấy password mới cùng lý do

### Requirement: Giới hạn số yêu cầu
Server SHALL giới hạn mỗi IP 30 lần tạo room và 30 lần nhập mã mỗi phút, và giới hạn 1.000 kết nối cùng lúc trên toàn server.

#### Scenario: Vượt giới hạn theo IP
- **WHEN** một IP vượt giới hạn tạo room hoặc nhập mã
- **THEN** yêu cầu bị từ chối kèm thông báo thử lại sau một phút, và các IP khác không bị ảnh hưởng

#### Scenario: Server đầy
- **WHEN** đã có 1.000 kết nối
- **THEN** kết nối mới bị từ chối, và các kết nối đang có vẫn hoạt động

### Requirement: Mã hết hạn
Server SHALL đóng room sau 10 phút kể từ khi tạo nếu không có máy nào đang chờ hoặc đã vào.

#### Scenario: Hết hạn
- **WHEN** 10 phút trôi qua mà chưa có máy nào vào
- **THEN** mã không dùng được nữa, và máy A thấy mã đã hết hạn kèm nút lấy mã mới

#### Scenario: Đã có máy vào
- **WHEN** hai máy đã ghép trước khi hết 10 phút
- **THEN** room không bị đóng vì hết hạn

