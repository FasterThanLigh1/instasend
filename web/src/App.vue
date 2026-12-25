<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import PairingForm from "./PairingForm.vue";
import ReceivedFileList from "./ReceivedFileList.vue";
import TransferPanel from "./TransferPanel.vue";
import { readCodeHash, type RoomCode } from "./codeLink";
import { chooseLanguage, language } from "./language";
import { savedRoom } from "./savedRoom";
import { ScreenWakeLock } from "./screenWakeLock";
import { Session } from "./session";
import { describeProblem, texts, type CodeNotice, type Problem } from "./texts";
import { ReceivedFiles, type ReceivedFile } from "./transfer/receivedFiles";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

type Phase = "starting" | "ready" | "joinRequested" | "waitingForHost" | "connecting" | "connected" | "ended";

const phase = ref<Phase>("starting");
const roomId = ref("");
const password = ref("");
const typedRoomId = ref("");
const typedPassword = ref("");
const codeNotice = ref<CodeNotice | null>(null);
const reconnecting = ref(false);
const joinError = ref<Problem | null>(null);
const endReason = ref<Problem | null>(null);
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
  codeNotice.value = null;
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
      codeNotice.value = "passwordChanged";
    },
    onCodeLost() {
      codeNotice.value = "codeLost";
      phase.value = "starting";
    },
    onReconnecting: () => (reconnecting.value = true),
    onJoinRequested: () => (phase.value = "joinRequested"),
    onJoinRequestCancelled: () => (phase.value = "ready"),
    onJoinRejected(reason) {
      joinError.value = reason;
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

function showError(problem: Problem) {
  if (phase.value === "starting") {
    // Without a code there is nothing to show but the error.
    session.close();
    showEnded(problem);
    return;
  }
  joinError.value = problem;
  if (phase.value === "waitingForHost") phase.value = "ready";
}

function showEnded(reason: Problem) {
  endReason.value = reason;
  // The code may still be valid, so trying again keeps it.
  canRetry.value = reason === "serverUnreachable";
  phase.value = "ended";
}

function getNewCode() {
  joinError.value = null;
  session.leave();
  startSession();
}

function join(otherRoomId: string, otherPassword: string) {
  joinError.value = null;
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
    <header>
      <h1>Instasend</h1>
      <button v-if="language === 'vi'" lang="en" @click="chooseLanguage('en')">English</button>
      <button v-else lang="vi" @click="chooseLanguage('vi')">Tiếng Việt</button>
    </header>

    <p v-if="phase === 'starting'" role="status">{{ texts.gettingCode }}</p>

    <PairingForm
      v-else-if="phase === 'ready' || phase === 'waitingForHost'"
      v-model:typed-room-id="typedRoomId"
      v-model:typed-password="typedPassword"
      :room-id="roomId"
      :password="password"
      :notice="codeNotice ? texts.codeNotices[codeNotice] : ''"
      :reconnecting="reconnecting"
      :waiting="phase === 'waitingForHost'"
      :error="joinError ? describeProblem(joinError) : ''"
      @join="join"
      @new-code="getNewCode"
    />

    <section v-else-if="phase === 'joinRequested'" role="alert">
      <h2>{{ texts.deviceWantsToConnect }}</h2>
      <div class="actions">
        <button class="primary" :disabled="reconnecting" @click="session.acceptGuest()">{{ texts.acceptDevice }}</button>
        <button :disabled="reconnecting" @click="rejectGuest">{{ texts.declineDevice }}</button>
        <span v-if="reconnecting" role="status">{{ texts.reconnecting }}</span>
      </div>
    </section>

    <p v-else-if="phase === 'connecting'" role="status">{{ texts.connecting }}</p>

    <section v-else-if="phase === 'ended' && endReason">
      <p class="error" role="alert">{{ describeProblem(endReason) }}</p>
      <button v-if="canRetry" class="primary" @click="startSession">{{ texts.tryAgain }}</button>
      <button v-else class="primary" @click="getNewCode">{{ texts.getNewCode }}</button>
    </section>

    <p v-if="phase === 'connected' && !canKeepScreenOn">{{ texts.keepScreenOn }}</p>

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
