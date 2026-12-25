<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import PairingForm from "./PairingForm.vue";
import ReceivedFileList from "./ReceivedFileList.vue";
import TransferPanel from "./TransferPanel.vue";
import { ScreenWakeLock } from "./screenWakeLock";
import { Session, type EndReason } from "./session";
import { END_TEXTS } from "./texts";
import { ReceivedFiles, type ReceivedFile } from "./transfer/receivedFiles";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

type Phase = "starting" | "ready" | "joinRequested" | "waitingForHost" | "connecting" | "connected" | "ended";

const phase = ref<Phase>("starting");
const roomId = ref("");
const password = ref("");
const passwordChanged = ref(false);
const joinError = ref("");
const endMessage = ref("");
const canKeepScreenOn = ref(true);
const outgoing = ref<OutgoingFile | null>(null);
const incoming = ref<IncomingFile | null>(null);
const files = ref<ReceivedFile[]>([]);

const receivedFiles = new ReceivedFiles((changed) => (files.value = changed));
const screenWakeLock = new ScreenWakeLock((available) => (canKeepScreenOn.value = available));
let session: Session;

watch(phase, (current) => {
  if (current === "connected") screenWakeLock.start();
  else screenWakeLock.stop();
});

function startSession() {
  session?.close();
  phase.value = "starting";
  passwordChanged.value = false;
  outgoing.value = null;
  incoming.value = null;
  session = new Session(receivedFiles, {
    onRoomCreated(newRoomId, newPassword) {
      roomId.value = newRoomId;
      password.value = newPassword;
      phase.value = "ready";
    },
    onPasswordChanged(newPassword) {
      password.value = newPassword;
      passwordChanged.value = true;
    },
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
    phase.value = "ended";
    return;
  }
  joinError.value = message;
  if (phase.value === "waitingForHost") phase.value = "ready";
}

function showEnded(reason: EndReason) {
  endMessage.value = END_TEXTS[reason];
  phase.value = "ended";
}

function getNewCode() {
  joinError.value = "";
  startSession();
}

function join(otherRoomId: string, otherPassword: string) {
  joinError.value = "";
  phase.value = "waitingForHost";
  session.join(otherRoomId, otherPassword);
}

function rejectGuest() {
  session.rejectGuest();
  phase.value = "ready";
}

/** Closing right away tells the other device, instead of leaving it to time out. */
function endSessionOnLeave() {
  session.close();
  showEnded("connectionLost");
}

function warnAboutUnsavedFiles(event: BeforeUnloadEvent) {
  if (files.value.length > 0) event.preventDefault();
}

onMounted(() => {
  startSession();
  window.addEventListener("pagehide", endSessionOnLeave);
  window.addEventListener("beforeunload", warnAboutUnsavedFiles);
});

onBeforeUnmount(() => {
  screenWakeLock.stop();
  session.close();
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
      :room-id="roomId"
      :password="password"
      :password-changed="passwordChanged"
      :waiting="phase === 'waitingForHost'"
      :error="joinError"
      @join="join"
      @cancel="getNewCode"
    />

    <section v-else-if="phase === 'joinRequested'" role="alert">
      <h2>Một máy muốn kết nối</h2>
      <div class="actions">
        <button class="primary" @click="session.acceptGuest()">Chấp nhận</button>
        <button @click="rejectGuest">Từ chối</button>
      </div>
    </section>

    <p v-else-if="phase === 'connecting'" role="status">Đang nối hai máy…</p>

    <section v-else-if="phase === 'ended'">
      <p class="error" role="alert">{{ endMessage }}</p>
      <button class="primary" @click="getNewCode">Lấy mã mới</button>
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
