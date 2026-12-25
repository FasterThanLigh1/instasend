<script setup lang="ts">
import { computed, ref } from "vue";
import { describeIncoming, describeOutgoing, formatSize, texts } from "./texts";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

const props = defineProps<{
  connected: boolean;
  outgoing: OutgoingFile | null;
  incoming: IncomingFile | null;
}>();
const emit = defineEmits<{ send: [file: File]; accept: []; decline: [] }>();

const fileInput = ref<HTMLInputElement>();
const isSending = computed(() => props.outgoing?.status === "waiting" || props.outgoing?.status === "sending");

function sendChosenFile() {
  const input = fileInput.value!;
  const file = input.files?.[0];
  if (file) emit("send", file);
  // Lets the user choose the same file again.
  input.value = "";
}
</script>

<template>
  <section aria-labelledby="send-title">
    <h2 id="send-title">{{ texts.sendFile }}</h2>
    <p v-if="connected" class="success" role="status">{{ texts.connected }}</p>
    <input ref="fileInput" type="file" hidden @change="sendChosenFile" />
    <button v-if="connected" class="primary" :disabled="isSending" @click="fileInput!.click()">{{ texts.chooseFile }}</button>
    <div v-if="outgoing" class="file">
      <p class="file-name">{{ outgoing.name }} ({{ formatSize(outgoing.size) }})</p>
      <progress
        v-if="outgoing.status === 'sending'"
        :aria-label="texts.sendProgress"
        :value="outgoing.sentBytes"
        :max="outgoing.size || 1"
      />
      <p :class="{ error: outgoing.status === 'failed', success: outgoing.status === 'done' }">
        {{ describeOutgoing(outgoing) }}
      </p>
    </div>
  </section>

  <section v-if="incoming" aria-labelledby="receive-title">
    <h2 id="receive-title">{{ texts.receiveFile }}</h2>
    <div class="file">
      <p class="file-name">{{ incoming.name }} ({{ formatSize(incoming.size) }})</p>
      <progress
        v-if="incoming.status === 'receiving'"
        :aria-label="texts.receiveProgress"
        :value="incoming.receivedBytes"
        :max="incoming.size || 1"
      />
      <p :class="{ error: incoming.status === 'failed', success: incoming.status === 'done' }">
        {{ describeIncoming(incoming) }}
      </p>
      <div v-if="incoming.status === 'offered'" class="actions">
        <button class="primary" @click="emit('accept')">{{ texts.acceptFile }}</button>
        <button @click="emit('decline')">{{ texts.declineFile }}</button>
      </div>
    </div>
  </section>
</template>
