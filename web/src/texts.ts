import type { EndReason } from "./session";
import type { IncomingFile, ReceiveError } from "./transfer/receiver";
import type { OutgoingFile, SendError } from "./transfer/sender";

const BYTES_PER_KB = 1024;
const BYTES_PER_MB = 1024 * 1024;

export const END_TEXTS: Record<EndReason, string> = {
  serverUnreachable: "Không kết nối được tới server. Kiểm tra server còn chạy và máy này còn Wi-Fi.",
  openInOtherTab: "Mã này đang được dùng ở tab khác. Lấy mã mới nếu muốn dùng tab này.",
  roomExpired: "Mã đã hết hạn vì chưa có máy nào kết nối. Lấy mã mới để tiếp tục.",
  peerLeft: "Máy kia đã rời đi. Lấy mã mới để kết nối lại.",
  cannotConnect:
    "Hai máy không nối được với nhau. Kiểm tra hai máy dùng cùng Wi-Fi, không phải Wi-Fi khách, và trình duyệt được phép truy cập mạng cục bộ.",
  connectionLost: "Đã mất kết nối với máy kia. Giữ trang này mở trên cả hai máy rồi lấy mã mới.",
};

export const CODE_NOTICES = {
  passwordChanged: "Password đã đổi vì có người nhập sai nhiều lần. Dùng password mới ở trên.",
  codeLost: "Mã cũ không còn dùng được. Gửi mã mới ở trên cho người kia.",
};

const SEND_ERROR_TEXTS: Record<SendError, string> = {
  tooLarge: "File lớn hơn 100 MB. Hãy chọn file nhỏ hơn.",
  declined: "Máy kia không nhận file này.",
  notEnoughSpace: "Máy kia còn file chưa lưu nên không đủ chỗ. Lưu các file đó rồi gửi lại.",
  unreadable: "Không đọc được file. Kiểm tra file còn trên máy rồi chọn lại.",
  receiverFailed: "Máy kia nhận bị lỗi. Hãy gửi lại.",
  connectionLost: "Mất kết nối, file chưa gửi xong.",
};

const RECEIVE_ERROR_TEXTS: Record<ReceiveError, string> = {
  notEnoughSpace: "Không đủ chỗ để nhận. Lưu các file bên dưới, bấm Đã lưu, rồi nhờ máy kia gửi lại.",
  invalidData: "File nhận bị lỗi. Nhờ máy kia gửi lại.",
  senderStopped: "Máy kia ngừng gửi, file chưa nhận xong.",
  connectionLost: "Mất kết nối, file chưa nhận xong.",
};

export function describeOutgoing(outgoing: OutgoingFile): string {
  switch (outgoing.status) {
    case "waiting":
      return "Đang chờ máy kia đồng ý";
    case "sending":
      return `Đang gửi ${percent(outgoing.sentBytes, outgoing.size)}%`;
    case "done":
      return "Đã gửi xong";
    case "failed":
      return outgoing.error ? SEND_ERROR_TEXTS[outgoing.error] : "";
  }
}

export function describeIncoming(incoming: IncomingFile): string {
  switch (incoming.status) {
    case "offered":
      return "Máy kia muốn gửi file này";
    case "receiving":
      return `Đang nhận ${percent(incoming.receivedBytes, incoming.size)}%`;
    case "done":
      return "Đã nhận xong";
    case "failed":
      return incoming.error ? RECEIVE_ERROR_TEXTS[incoming.error] : "";
  }
}

export function formatSize(bytes: number): string {
  if (bytes < BYTES_PER_KB) return `${bytes} B`;
  if (bytes < BYTES_PER_MB) return `${Math.round(bytes / BYTES_PER_KB)} KB`;
  return `${(bytes / BYTES_PER_MB).toLocaleString("vi", { maximumFractionDigits: 1 })} MB`;
}

function percent(part: number, total: number): number {
  return total === 0 ? 100 : Math.floor((part / total) * 100);
}
