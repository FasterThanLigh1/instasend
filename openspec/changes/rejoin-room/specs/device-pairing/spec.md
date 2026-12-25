## ADDED Requirements

### Requirement: Vào lại room
Hệ thống SHALL giữ room của máy A khi máy đó mất kết nối tới server trước khi chấp nhận máy B, và SHALL cho đúng trang đó vào lại mà không cần thao tác của người dùng. Việc vào lại MUST cần một token bí mật, không chỉ ID và password.

#### Scenario: Chuyển sang app khác rồi quay lại
- **WHEN** máy A mất kết nối khi đang hiện mã, rồi người dùng quay lại trang trước khi mã hết hạn
- **THEN** trang tự vào lại và vẫn hiện đúng ID và password cũ

#### Scenario: Tải lại trang
- **WHEN** người dùng tải lại trang đang hiện mã
- **THEN** trang hiện lại đúng mã cũ

#### Scenario: Máy B nhập mã khi máy A vắng
- **WHEN** máy B nhập đúng mã trong lúc máy A mất kết nối
- **THEN** máy B thấy đang chờ và biết người kia cần mở lại trang, và máy A thấy yêu cầu kết nối ngay khi quay lại

#### Scenario: Password đổi khi máy A vắng
- **WHEN** password của room bị đổi vì nhập sai nhiều lần trong lúc máy A mất kết nối
- **THEN** khi quay lại, máy A thấy password mới cùng lý do

#### Scenario: Không vào lại được
- **WHEN** trang vào lại nhưng server không còn room đó
- **THEN** trang hiện mã mới và báo rõ mã cũ không dùng được nữa

#### Scenario: Token sai
- **WHEN** một client gửi token không khớp room nào
- **THEN** server từ chối và không cho biết có room nào đang mở

#### Scenario: Mở cùng mã ở hai tab
- **WHEN** một tab khác vào lại cùng room
- **THEN** tab mới giữ room, còn tab cũ báo mã đang được dùng ở tab khác và không tự giành lại

### Requirement: Lấy mã mới
Trang SHALL cho người dùng lấy mã mới bất cứ lúc nào khi đang hiện mã.

#### Scenario: Bấm lấy mã mới
- **WHEN** người dùng bấm "Lấy mã mới"
- **THEN** trang hiện mã khác, mã cũ không dùng được nữa ngay lập tức

### Requirement: Giới hạn kết nối theo IP
Server SHALL giới hạn mỗi IP 100 kết nối cùng lúc.

#### Scenario: Một IP mở quá nhiều kết nối
- **WHEN** một IP đã có 100 kết nối và mở thêm
- **THEN** kết nối mới bị từ chối, còn các IP khác vẫn kết nối được

## MODIFIED Requirements

### Requirement: Mã hết hạn
Server SHALL đóng room sau 10 phút kể từ khi tạo nếu máy A chưa chấp nhận máy nào, trừ khi máy A đang có mặt và có một máy đang chờ. Mất kết nối và vào lại MUST NOT kéo dài thời hạn này.

#### Scenario: Hết hạn
- **WHEN** 10 phút trôi qua mà chưa có máy nào vào
- **THEN** mã không dùng được nữa, và máy A thấy mã đã hết hạn kèm nút lấy mã mới

#### Scenario: Đã có máy vào
- **WHEN** hai máy đã ghép trước khi hết 10 phút
- **THEN** room không bị đóng vì hết hạn

#### Scenario: Máy A không quay lại
- **WHEN** 10 phút trôi qua mà máy A vẫn mất kết nối và có máy B đang chờ
- **THEN** room bị đóng, và máy B được báo là máy kia đã rời đi

#### Scenario: Quay lại sau khi hết hạn
- **WHEN** máy A quay lại sau khi mã đã hết hạn
- **THEN** trang hiện mã mới và báo rõ mã cũ không dùng được nữa
