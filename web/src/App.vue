<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import PairingForm from "./PairingForm.vue";
import ReceivedFileList from "./ReceivedFileList.vue";
import TransferPanel from "./TransferPanel.vue";
import { Session, type EndReason } from "./session";
import { END_TEXTS } from "./texts";
import { ReceivedFiles, type ReceivedFile } from "./transfer/receivedFiles";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

type Phase = "starting" | "ready" | "joinRequested" | "waitingForHost" | "connecting" | "connected" | "ended";

const phase = ref<Phase>("starting");
const roomId = ref("");
const password = ref("");
const joinError = ref("");
const endReason = ref<EndReason>("connectionLost");
const outgoing = ref<OutgoingFile | null>(null);
const incoming = ref<IncomingFile | null>(null);
const files = ref<ReceivedFile[]>([]);

const receivedFiles = new ReceivedFiles((changed) => (files.value = changed));
let session: Session;

function startSession() {
  session?.close();
  phase.value = "starting";
  outgoing.value = null;
  incoming.value = null;
  session = new Session(receivedFiles, {
    onRoomCreated(newRoomId, newPassword) {
      roomId.value = newRoomId;
      password.value = newPassword;
      phase.value = "ready";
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
    onError(message) {
      joinError.value = message;
      if (phase.value === "waitingForHost") phase.value = "ready";
    },
    onEnded: showEnded,
  });
}

function showEnded(reason: EndReason) {
  endReason.value = reason;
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
      <p class="error" role="alert">{{ END_TEXTS[endReason] }}</p>
      <button class="primary" @click="getNewCode">Lấy mã mới</button>
    </section>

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
