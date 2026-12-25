<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import PairingForm from "./PairingForm.vue";
import ReceivedFileList from "./ReceivedFileList.vue";
import TransferPanel from "./TransferPanel.vue";
import { readCodeHash, type RoomCode } from "./codeLink";
import { savedRoom } from "./savedRoom";
import { ScreenWakeLock } from "./screenWakeLock";
import { Session, type EndReason } from "./session";
import { CODE_NOTICES, END_TEXTS } from "./texts";
import { ReceivedFiles, type ReceivedFile } from "./transfer/receivedFiles";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

type Phase = "starting" | "ready" | "joinRequested" | "waitingForHost" | "connecting" | "connected" | "ended";

const phase = ref<Phase>("starting");
const roomId = ref("");
const password = ref("");
const typedRoomId = ref("");
const typedPassword = ref("");
const codeNotice = ref("");
const reconnecting = ref(false);
const joinError = ref("");
const endMessage = ref("");
const canRetry = ref(false);
const canKeepScreenOn = ref(true);
const outgoing = ref<OutgoingFile | null>(null);
const incoming = ref<IncomingFile | null>(null);
const files = ref<ReceivedFile[]>([]);

const receivedFiles = new ReceivedFiles((changed) => (files.value = changed));
const screenWakeLock = new ScreenWakeLock((available) => (canKeepScreenOn.value = available));
let session: Session;
/** Waits here until this device has its own room, which joining needs. */
let scannedCode: RoomCode | null = null;

watch(phase, (current) => {
  if (current === "connected") screenWakeLock.start();
  else screenWakeLock.stop();
});

function startSession() {
  session?.close();
  phase.value = "starting";
  codeNotice.value = "";
  reconnecting.value = false;
  outgoing.value = null;
  incoming.value = null;
  session = new Session(receivedFiles, {
    onRoomReady(newRoomId, newPassword) {
      reconnecting.value = false;
      roomId.value = newRoomId;
      password.value = newPassword;
      if (scannedCode) joinScannedRoom(scannedCode);
      else phase.value = "ready";
    },
    onPasswordChanged(newPassword) {
      password.value = newPassword;
      codeNotice.value = CODE_NOTICES.passwordChanged;
    },
    onCodeLost() {
      codeNotice.value = CODE_NOTICES.codeLost;
      phase.value = "starting";
    },
    onReconnecting: () => (reconnecting.value = true),
    onJoinRequested: () => (phase.value = "joinRequested"),
    onJoinRequestCancelled: () => (phase.value = "ready"),
    onJoinRejected(reason, message) {
      joinError.value = message;
      // The server closed this device's own room when it asked to join.
      if (reason === "declined") startSession();
      else phase.value = "ready";
    },
    onConnecting: () => (phase.value = "connecting"),
    onConnected: () => (phase.value = "connected"),
    onOutgoingChange: (changed) => (outgoing.value = changed),
    onIncomingChange: (changed) => (incoming.value = changed),
    onError: showError,
    onEnded: showEnded,
  });
}

function showError(message: string) {
  if (phase.value === "starting") {
    // Without a code there is nothing to show but the error.
    session.close();
    endMessage.value = message;
    canRetry.value = false;
    phase.value = "ended";
    return;
  }
  joinError.value = message;
  if (phase.value === "waitingForHost") phase.value = "ready";
}

function showEnded(reason: EndReason) {
  endMessage.value = END_TEXTS[reason];
  // The code may still be valid, so trying again keeps it.
  canRetry.value = reason === "serverUnreachable";
  phase.value = "ended";
}

function getNewCode() {
  joinError.value = "";
  session.leave();
  startSession();
}

function join(otherRoomId: string, otherPassword: string) {
  joinError.value = "";
  phase.value = "waitingForHost";
  session.join(otherRoomId, otherPassword);
}

function joinScannedRoom(code: RoomCode) {
  scannedCode = null;
  join(code.roomId, code.password);
}

/** Takes the code out of the address too, so a reload does not use it again. */
function takeCodeFromAddress(): RoomCode | null {
  const code = readCodeHash(window.location.hash);
  if (window.location.hash) history.replaceState(null, "", window.location.pathname);
  return code;
}

function rememberScannedCode(code: RoomCode) {
  scannedCode = code;
  typedRoomId.value = code.roomId;
  typedPassword.value = code.password;
}

/** Browsers can open a scanned code in a tab that already shows Instasend, without loading it again. */
function openScannedCode() {
  const code = takeCodeFromAddress();
  const hasOtherDevice = phase.value === "connecting" || phase.value === "connected";
  if (!code || hasOtherDevice) return;
  rememberScannedCode(code);
  getNewCode();
}

function rejectGuest() {
  session.rejectGuest();
  phase.value = "ready";
}

/** Closing right away tells the other device, instead of leaving it to time out. */
function endSessionOnLeave() {
  // A code that is still being shown must survive a reload.
  const involvesOtherDevice = ["waitingForHost", "connecting", "connected"].includes(phase.value);
  if (!involvesOtherDevice) return;
  session.close();
  showEnded("connectionLost");
}

function warnAboutUnsavedFiles(event: BeforeUnloadEvent) {
  if (files.value.length > 0) event.preventDefault();
}

onMounted(() => {
  const code = takeCodeFromAddress();
  if (code) {
    savedRoom.clear();
    rememberScannedCode(code);
  }
  startSession();
  window.addEventListener("hashchange", openScannedCode);
  window.addEventListener("pagehide", endSessionOnLeave);
  window.addEventListener("beforeunload", warnAboutUnsavedFiles);
});

onBeforeUnmount(() => {
  screenWakeLock.stop();
  session.close();
  window.removeEventListener("hashchange", openScannedCode);
  window.removeEventListener("pagehide", endSessionOnLeave);
  window.removeEventListener("beforeunload", warnAboutUnsavedFiles);
});
</script>

<template>
  <main>
    <h1>Instasend</h1>

    <p v-if="phase === 'starting'" role="status">Đang lấy mã…</p>

    <PairingForm
      v-else-if="phase === 'ready' || phase === 'waitingForHost'"
      v-model:typed-room-id="typedRoomId"
      v-model:typed-password="typedPassword"
      :room-id="roomId"
      :password="password"
      :notice="codeNotice"
      :reconnecting="reconnecting"
      :waiting="phase === 'waitingForHost'"
      :error="joinError"
      @join="join"
      @new-code="getNewCode"
    />

    <section v-else-if="phase === 'joinRequested'" role="alert">
      <h2>Một máy muốn kết nối</h2>
      <div class="actions">
        <button class="primary" :disabled="reconnecting" @click="session.acceptGuest()">Chấp nhận</button>
        <button :disabled="reconnecting" @click="rejectGuest">Từ chối</button>
        <span v-if="reconnecting" role="status">Đang kết nối lại…</span>
      </div>
    </section>

    <p v-else-if="phase === 'connecting'" role="status">Đang nối hai máy…</p>

    <section v-else-if="phase === 'ended'">
      <p class="error" role="alert">{{ endMessage }}</p>
      <button v-if="canRetry" class="primary" @click="startSession">Thử lại</button>
      <button v-else class="primary" @click="getNewCode">Lấy mã mới</button>
    </section>

    <p v-if="phase === 'connected' && !canKeepScreenOn">Giữ màn hình sáng để không mất kết nối.</p>

    <TransferPanel
      v-if="phase === 'connected' || outgoing || incoming"
      :connected="phase === 'connected'"
      :outgoing="outgoing"
      :incoming="incoming"
      @send="(file) => session.sendFile(file)"
      @accept="session.acceptFile()"
      @decline="session.declineFile()"
    />

    <ReceivedFileList v-if="files.length > 0" :files="files" @saved="(id) => receivedFiles.remove(id)" />
  </main>
</template>
