## ADDED Requirements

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
