# device-pairing Specification

## Purpose
Cho hai máy trong cùng Wi-Fi ghép với nhau bằng ID, password hoặc mã QR dùng một lần, và bắt máy được xin phải chấp nhận trước khi nối thẳng với nhau mà không cần tài khoản.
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
Server SHALL giới hạn mỗi IP 30 lần tạo room và 30 lần xin vào room mỗi phút, tính chung cả nhập mã và chạm vào thiết bị ở gần, và giới hạn 1.000 kết nối cùng lúc trên toàn server.

#### Scenario: Vượt giới hạn theo IP
- **WHEN** một IP vượt giới hạn tạo room hoặc xin vào room
- **THEN** yêu cầu bị từ chối kèm thông báo thử lại sau một phút, và các IP khác không bị ảnh hưởng

#### Scenario: Server đầy
- **WHEN** đã có 1.000 kết nối
- **THEN** kết nối mới bị từ chối, và các kết nối đang có vẫn hoạt động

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

### Requirement: Hiện mã QR
Trang SHALL hiện một mã QR cùng lúc với ID và password. Mã QR MUST chứa địa chỉ của chính trang đang mở cùng ID và password hiện tại, và quét được ở cả giao diện sáng và tối.

#### Scenario: Hiện mã
- **WHEN** trang hiện ID và password
- **THEN** trang hiện mã QR ứng với đúng ID và password đó

#### Scenario: Mã thay đổi
- **WHEN** người dùng lấy mã mới, hoặc server đổi password
- **THEN** mã QR đổi theo ngay

### Requirement: Vào room bằng mã QR
Khi được mở từ mã QR, trang SHALL tự gửi yêu cầu vào room mà không cần người dùng gõ hay bấm gì. Yêu cầu này MUST qua cùng các kiểm tra và giới hạn như khi nhập tay, và máy A vẫn MUST chấp nhận trước khi hai máy kết nối.

#### Scenario: Quét mã còn dùng được
- **WHEN** máy B quét QR của máy A bằng app Camera và mở trang
- **THEN** máy B thấy đang chờ chấp nhận, và máy A thấy yêu cầu kết nối

#### Scenario: Mã không còn dùng được
- **WHEN** máy B quét QR đã hết hạn hoặc có password cũ
- **THEN** máy B thấy lỗi ở form nhập mã, với ID và password từ QR đã điền sẵn

#### Scenario: Quét lần nữa khi trang đã mở
- **WHEN** trình duyệt mở mã QR vừa quét trong tab Instasend có sẵn, và tab đó chưa nối với máy nào
- **THEN** trang gửi yêu cầu vào room theo mã vừa quét

#### Scenario: Quét khi đang nối với máy khác
- **WHEN** trình duyệt mở mã QR trong tab đang nối với một máy khác
- **THEN** kết nối và các file trong tab đó được giữ nguyên

#### Scenario: Địa chỉ không đúng dạng
- **WHEN** phần sau dấu `#` của địa chỉ không phải một mã hợp lệ
- **THEN** trang mở như bình thường

### Requirement: Giữ kín password trong địa chỉ
Password trong địa chỉ QR MUST NOT được gửi tới server web khi tải trang, và trang SHALL xóa nó khỏi thanh địa chỉ ngay khi mở.

#### Scenario: Tải trang từ QR
- **WHEN** trang được mở từ mã QR
- **THEN** yêu cầu tải trang không chứa ID và password, và thanh địa chỉ không còn chúng sau khi trang mở

