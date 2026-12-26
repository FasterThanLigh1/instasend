<script setup lang="ts">
import { CircleAlert, Languages, LoaderCircle, MonitorSmartphone } from "@lucide/vue";
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import PairingForm from "./PairingForm.vue";
import StatusAnnouncer from "./StatusAnnouncer.vue";
import StatusPanel from "./StatusPanel.vue";
import TransferPanel from "./TransferPanel.vue";
import { readCodeHash, type RoomCode } from "./codeLink";
import { detectDeviceType } from "./deviceType";
import { chooseLanguage, language } from "./language";
import { restoreFocus } from "./restoreFocus";
import { savedRoom } from "./savedRoom";
import { ScreenWakeLock } from "./screenWakeLock";
import { Session } from "./session";
import type { Device } from "./signaling";
import { describeDevice, describeProblem, texts, type CodeNotice, type Problem } from "./texts";
import { ReceivedFiles, type ReceivedFile } from "./transfer/receivedFiles";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

type Phase = "starting" | "ready" | "joinRequested" | "waitingForHost" | "connecting" | "connected" | "ended";

const deviceType = detectDeviceType(navigator);

const phase = ref<Phase>("starting");
const roomId = ref("");
const password = ref("");
const typedRoomId = ref("");
const typedPassword = ref("");
const codeNotice = ref<CodeNotice | null>(null);
const reconnecting = ref(false);
const nearbyDevices = ref<Device[]>([]);
/** The device this one last asked to join from the list, or null when a code was used. */
const chosenDevice = ref<Device | null>(null);
const askingGuest = ref<Device | null>(null);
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

watch(phase, () => restoreFocus("panels"));
watch([() => incoming.value?.status, () => files.value.length], () => restoreFocus("receive-title"));

/** Shows a problem next to what caused it: the list or the form. */
const nearbyError = computed(() => {
  if (!joinError.value || !chosenDevice.value) return "";
  return describeProblem(joinError.value === "roomFull" ? "deviceBusy" : joinError.value);
});
const codeError = computed(() => (joinError.value && !chosenDevice.value ? describeProblem(joinError.value) : ""));

const waitingText = computed(() =>
  chosenDevice.value ? texts.value.waitingForDevice(describeDevice(chosenDevice.value)) : texts.value.waitingForHost,
);

const connectionStatus = computed(() => {
  if (reconnecting.value) return texts.value.reconnecting;
  switch (phase.value) {
    case "starting":
      return texts.value.gettingCode;
    case "waitingForHost":
      return waitingText.value;
    case "connecting":
      return texts.value.connecting;
    case "connected":
      return texts.value.connected;
    default:
      return "";
  }
});

function startSession() {
  session?.close();
  phase.value = "starting";
  codeNotice.value = null;
  reconnecting.value = false;
  outgoing.value = null;
  incoming.value = null;
  session = new Session(deviceType, receivedFiles, {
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
    onNearbyChange: (changed) => (nearbyDevices.value = changed),
    onJoinRequested(guest) {
      joinError.value = null;
      askingGuest.value = guest;
      phase.value = "joinRequested";
    },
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
  chosenDevice.value = null;
  joinError.value = null;
  phase.value = "waitingForHost";
  session.join(otherRoomId, otherPassword);
}

function joinNearby(device: Device) {
  chosenDevice.value = device;
  joinError.value = null;
  phase.value = "waitingForHost";
  session.joinNearby(device.roomId);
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
  <main class="mx-auto grid max-w-4xl gap-6 px-4 py-6 md:py-12">
    <header class="flex items-center justify-between">
      <h1 class="text-2xl font-semibold tracking-tight">Instasend</h1>
      <Button v-if="language === 'vi'" variant="ghost" class="-mr-4" lang="en" @click="chooseLanguage('en')">
        <Languages />English
      </Button>
      <Button v-else variant="ghost" class="-mr-4" lang="vi" @click="chooseLanguage('vi')"><Languages />Tiếng Việt</Button>
    </header>

    <StatusAnnouncer :connection="connectionStatus" :outgoing="outgoing" :incoming="incoming" />

    <div id="panels" tabindex="-1" class="grid gap-6 outline-none">
      <StatusPanel v-if="phase === 'starting'">
        <LoaderCircle class="size-8 text-muted-foreground motion-safe:animate-spin" />
        <p>{{ texts.gettingCode }}</p>
      </StatusPanel>

      <PairingForm
        v-else-if="phase === 'ready'"
        v-model:typed-room-id="typedRoomId"
        v-model:typed-password="typedPassword"
        :room-id="roomId"
        :password="password"
        :notice="codeNotice ? texts.codeNotices[codeNotice] : ''"
        :nearby-devices="nearbyDevices"
        :nearby-error="nearbyError"
        :reconnecting="reconnecting"
        :error="codeError"
        :code-is-wrong="joinError === 'wrongCredentials'"
        @join="join"
        @join-nearby="joinNearby"
        @new-code="getNewCode"
      />

      <StatusPanel v-else-if="phase === 'waitingForHost'">
        <LoaderCircle class="size-8 text-muted-foreground motion-safe:animate-spin" />
        <p class="max-w-sm text-balance">{{ waitingText }}</p>
        <p class="text-muted-foreground">{{ texts.thisDevice(describeDevice({ roomId, deviceType })) }}</p>
        <Button variant="outline" @click="getNewCode">{{ texts.cancel }}</Button>
      </StatusPanel>

      <StatusPanel v-else-if="phase === 'joinRequested'" role="alert">
        <MonitorSmartphone class="size-8" />
        <h2 class="text-lg font-semibold">
          {{ askingGuest ? texts.deviceWantsToConnect(describeDevice(askingGuest)) : texts.unknownDeviceWantsToConnect }}
        </h2>
        <div class="flex flex-wrap justify-center gap-2">
          <Button :disabled="reconnecting" @click="session.acceptGuest()">{{ texts.acceptDevice }}</Button>
          <Button variant="outline" :disabled="reconnecting" @click="rejectGuest">{{ texts.declineDevice }}</Button>
        </div>
        <p v-if="reconnecting">{{ texts.reconnecting }}</p>
      </StatusPanel>

      <StatusPanel v-else-if="phase === 'connecting'">
        <LoaderCircle class="size-8 text-muted-foreground motion-safe:animate-spin" />
        <p>{{ texts.connecting }}</p>
      </StatusPanel>

      <!-- Shorter when files wait below, so their Download button stays in view. -->
      <StatusPanel v-else-if="phase === 'ended' && endReason" :class="{ 'md:min-h-80': files.length > 0 }">
        <CircleAlert class="size-8 text-destructive" />
        <p class="max-w-md text-balance" role="alert">{{ describeProblem(endReason) }}</p>
        <Button v-if="canRetry" :variant="files.length > 0 ? 'outline' : 'default'" @click="startSession">{{ texts.tryAgain }}</Button>
        <Button v-else :variant="files.length > 0 ? 'outline' : 'default'" @click="getNewCode">{{ texts.getNewCode }}</Button>
      </StatusPanel>

      <Alert v-if="phase === 'connected' && !canKeepScreenOn" role="status">
        <CircleAlert />
        <AlertDescription>{{ texts.keepScreenOn }}</AlertDescription>
      </Alert>

      <TransferPanel
        :connected="phase === 'connected'"
        :main-action-elsewhere="phase !== 'connected' && phase !== 'ended'"
        :outgoing="outgoing"
        :incoming="incoming"
        :files="files"
        @send="(file) => session.sendFile(file)"
        @accept="session.acceptFile()"
        @decline="session.declineFile()"
        @saved="(id) => receivedFiles.remove(id)"
      />
    </div>
  </main>
</template>
