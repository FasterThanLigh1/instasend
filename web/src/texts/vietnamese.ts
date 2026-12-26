import type { EndReason } from "../session";
import type { DeviceType } from "../deviceType";
import type { JoinRejectedReason, ServerErrorCode } from "../signaling";
import type { ReceiveError } from "../transfer/receiver";
import type { SendError } from "../transfer/sender";

/** Why pairing failed or ended. */
export type Problem = "deviceBusy" | EndReason | JoinRejectedReason | ServerErrorCode;

export type CodeNotice = "passwordChanged" | "codeLost";

export const vietnamese = {
  gettingCode: "Đang lấy mã…",
  ownCode: "Mã của máy này",
  id: "ID",
  password: "Password",
  ownQrCode: "Mã QR của máy này",
  scanWithCamera: "Quét bằng app Camera trên điện thoại kia.",
  getNewCode: "Lấy mã mới",
  reconnecting: "Đang kết nối lại…",
  nearbyDevices: "Thiết bị ở gần",
  noNearbyDevices: "Mở Instasend trên máy kia, cùng Wi-Fi, để thấy máy đó ở đây.",
  connectTo: (device: string) => `Kết nối với ${device}`,
  deviceTypes: {
    iphone: "iPhone",
    ipad: "iPad",
    android: "Android",
    mac: "Mac",
    windows: "Windows",
    linux: "Linux",
    other: "Thiết bị",
  } satisfies Record<DeviceType, string>,
  enterOtherCode: "Nhập mã của máy kia",
  connect: "Kết nối",
  cancel: "Hủy",
  waitingForHost: "Đang chờ máy kia chấp nhận. Người kia cần mở trang Instasend để chấp nhận.",
  waitingForDevice: (device: string) => `Đang chờ ${device} chấp nhận`,
  thisDevice: (device: string) => `Máy này là ${device}`,
  unknownDeviceWantsToConnect: "Một máy muốn kết nối",
  deviceWantsToConnect: (device: string) => `${device} muốn kết nối`,
  acceptDevice: "Chấp nhận",
  declineDevice: "Từ chối",
  connecting: "Đang nối hai máy…",
  tryAgain: "Thử lại",
  keepScreenOn: "Giữ màn hình sáng để không mất kết nối.",

  sendFile: "Gửi file",
  connected: "Đã kết nối",
  chooseFile: "Chọn file",
  sendProgress: "Tiến độ gửi",
  waitingForReceiver: "Đang chờ máy kia đồng ý",
  sending: (percent: number) => `Đang gửi ${percent}%`,
  sent: "Đã gửi xong",

  receiveFile: "Nhận file",
  fileOffered: "Máy kia muốn gửi file này",
  acceptFile: "Nhận",
  declineFile: "Không nhận",
  receiveProgress: "Tiến độ nhận",
  receiving: (percent: number) => `Đang nhận ${percent}%`,
  received: "Đã nhận xong",
  nothingReceived: "File máy kia gửi sẽ hiện ở đây.",

  filesToSave: "File chờ lưu",
  download: "Tải về",
  downloadNamed: (fileName: string) => `Tải về ${fileName}`,
  saved: "Đã lưu",
  savedNamed: (fileName: string) => `Đã lưu ${fileName}, xóa khỏi trang`,

  codeNotices: {
    passwordChanged: "Password đã đổi vì có người nhập sai nhiều lần. Dùng password mới ở trên.",
    codeLost: "Mã cũ không còn dùng được. Gửi mã mới ở trên cho người kia.",
  } satisfies Record<CodeNotice, string>,

  problems: {
    serverUnreachable: "Không kết nối được tới server. Kiểm tra server còn chạy và máy này còn Wi-Fi.",
    openInOtherTab: "Mã này đang được dùng ở tab khác. Lấy mã mới nếu muốn dùng tab này.",
    roomExpired: "Mã đã hết hạn vì chưa có máy nào kết nối. Lấy mã mới để tiếp tục.",
    peerLeft: "Máy kia đã rời đi. Lấy mã mới để kết nối lại.",
    cannotConnect:
      "Hai máy không nối được với nhau. Kiểm tra hai máy dùng cùng Wi-Fi, không phải Wi-Fi khách, và trình duyệt được phép truy cập mạng cục bộ.",
    connectionLost: "Đã mất kết nối với máy kia. Giữ trang này mở trên cả hai máy rồi lấy mã mới.",
    wrongCredentials: "ID hoặc password không đúng. Kiểm tra lại mã trên máy kia.",
    blocked: "Đã nhập sai quá nhiều lần. Nhờ người kia bấm Lấy mã mới, rồi nhập mã đó.",
    roomFull: "Máy kia đang kết nối với máy khác. Hãy lấy mã mới trên máy kia.",
    deviceBusy: "Máy đó đang bận với máy khác. Hãy thử lại khi máy đó hiện lại trong danh sách.",
    deviceGone: "Máy đó không còn ở đây. Kiểm tra máy đó còn mở Instasend và cùng Wi-Fi.",
    declined: "Máy kia đã từ chối kết nối.",
    invalidMessage: "Trang web gửi dữ liệu không hợp lệ. Hãy tải lại trang.",
    notAllowed: "Thao tác này không còn dùng được. Hãy lấy mã mới rồi thử lại.",
    rateLimited: "Có quá nhiều yêu cầu từ mạng này. Hãy thử lại sau một phút.",
    serverError: "Server gặp lỗi. Hãy thử lại sau ít phút.",
  } satisfies Record<Problem, string>,

  sendErrors: {
    tooLarge: "File lớn hơn 100 MB. Hãy chọn file nhỏ hơn.",
    declined: "Máy kia không nhận file này.",
    notEnoughSpace: "Máy kia còn file chưa lưu nên không đủ chỗ. Lưu các file đó rồi gửi lại.",
    unreadable: "Không đọc được file. Kiểm tra file còn trên máy rồi chọn lại.",
    receiverFailed: "Máy kia nhận bị lỗi. Hãy gửi lại.",
    connectionLost: "Mất kết nối, file chưa gửi xong.",
  } satisfies Record<SendError, string>,

  receiveErrors: {
    notEnoughSpace: "Không đủ chỗ để nhận. Lưu các file bên dưới, bấm Đã lưu, rồi nhờ máy kia gửi lại.",
    invalidData: "File nhận bị lỗi. Nhờ máy kia gửi lại.",
    senderStopped: "Máy kia ngừng gửi, file chưa nhận xong.",
    connectionLost: "Mất kết nối, file chưa nhận xong.",
  } satisfies Record<ReceiveError, string>,
};

/** Every language has exactly these texts. */
export type Texts = typeof vietnamese;
