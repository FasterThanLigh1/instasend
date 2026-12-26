## MODIFIED Requirements

### Requirement: Vào room bằng ID và password
Khi máy B nhập mã, hệ thống SHALL chỉ chuyển yêu cầu vào room nếu ID và password đều đúng. Yêu cầu không có password MUST chỉ được nhận từ máy cùng mạng, theo `nearby-devices`. Server MUST kiểm tra mọi message từ client.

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
Hệ thống MUST NOT trao đổi thông tin kết nối giữa hai máy trước khi máy A chấp nhận. Lời hỏi ở máy A SHALL hiện loại máy và ID của máy B, dù máy B vào bằng cách chạm, nhập mã hay quét QR.

#### Scenario: Hiện máy đang xin
- **WHEN** máy B xin vào room của máy A
- **THEN** máy A thấy loại máy và ID của máy B, và máy B thấy ID của chính nó ở màn hình chờ để hai người so với nhau

#### Scenario: Máy B không có mã riêng
- **WHEN** máy B xin vào khi chưa được cấp ID
- **THEN** máy A vẫn thấy yêu cầu kết nối, với lời hỏi chung không có loại máy và ID

#### Scenario: Chấp nhận
- **WHEN** máy A bấm chấp nhận
- **THEN** hai máy nối thẳng với nhau, và cả hai thấy trạng thái đã kết nối

#### Scenario: Từ chối
- **WHEN** máy A bấm từ chối
- **THEN** máy B thấy thông báo bị từ chối, và room của máy A vẫn nhận được yêu cầu khác

### Requirement: Giới hạn số yêu cầu
Server SHALL giới hạn mỗi IP 30 lần tạo room và 30 lần xin vào room mỗi phút, tính chung cả nhập mã và chạm vào thiết bị ở gần, và giới hạn 1.000 kết nối cùng lúc trên toàn server.

#### Scenario: Vượt giới hạn theo IP
- **WHEN** một IP vượt giới hạn tạo room hoặc xin vào room
- **THEN** yêu cầu bị từ chối kèm thông báo thử lại sau một phút, và các IP khác không bị ảnh hưởng

#### Scenario: Server đầy
- **WHEN** đã có 1.000 kết nối
- **THEN** kết nối mới bị từ chối, và các kết nối đang có vẫn hoạt động
