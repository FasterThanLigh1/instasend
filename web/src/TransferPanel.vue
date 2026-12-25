<script setup lang="ts">
import { CircleAlert, CircleCheck, LoaderCircle, Upload } from "@lucide/vue";
import { computed, ref } from "vue";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import FileRow from "./FileRow.vue";
import ReceivedFileList from "./ReceivedFileList.vue";
import { describeIncoming, describeOutgoing, percent, texts } from "./texts";
import type { ReceivedFile } from "./transfer/receivedFiles";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

const props = defineProps<{
  connected: boolean;
  /** Another part of the page already has the main button. */
  mainActionElsewhere: boolean;
  outgoing: OutgoingFile | null;
  incoming: IncomingFile | null;
  files: ReceivedFile[];
}>();
const emit = defineEmits<{ send: [file: File]; accept: []; decline: []; saved: [id: number] }>();

const fileInput = ref<HTMLInputElement>();
const isSending = computed(() => props.outgoing?.status === "waiting" || props.outgoing?.status === "sending");
/** A finished file is already in the list of received files. */
const unfinishedIncoming = computed(() => (props.incoming?.status === "done" ? null : props.incoming));
const showsSending = computed(() => props.connected || props.outgoing !== null);
const showsReceiving = computed(
  () => props.connected || unfinishedIncoming.value !== null || props.files.length > 0,
);
/** Only one side has the main button: a file that waits for this person comes first. */
const receivingNeedsAction = computed(() => props.incoming?.status === "offered" || props.files.length > 0);

function sendChosenFile() {
  const input = fileInput.value!;
  const file = input.files?.[0];
  if (file) emit("send", file);
  // Lets the user choose the same file again.
  input.value = "";
}
</script>

<template>
  <Card v-if="showsSending || showsReceiving" class="gap-0 py-0 text-base" :class="{ 'md:min-h-116': connected }">
    <p v-if="connected" class="flex items-center gap-2 border-b px-6 py-4 font-medium text-success">
      <CircleCheck class="size-5" />{{ texts.connected }}
    </p>
    <div
      class="grid grow divide-y md:divide-x md:divide-y-0"
      :class="{ 'md:grid-cols-2': showsSending && showsReceiving }"
    >
      <section v-if="showsSending" class="grid content-start gap-5 p-6" aria-labelledby="send-title">
        <h2 id="send-title" class="text-lg font-semibold">{{ texts.sendFile }}</h2>
        <input ref="fileInput" type="file" hidden @change="sendChosenFile" />
        <Button
          v-if="connected"
          :variant="receivingNeedsAction ? 'outline' : 'default'"
          :disabled="isSending"
          @click="fileInput!.click()"
        >
          <Upload />{{ texts.chooseFile }}
        </Button>
        <FileRow v-if="outgoing" :name="outgoing.name" :size="outgoing.size">
          <Progress
            v-if="outgoing.status === 'sending'"
            :aria-label="texts.sendProgress"
            :model-value="percent(outgoing.sentBytes, outgoing.size)"
          />
          <p
            class="flex gap-1.5"
            :class="{ 'text-destructive': outgoing.status === 'failed', 'text-success': outgoing.status === 'done' }"
          >
            <LoaderCircle
              v-if="outgoing.status === 'waiting'"
              class="mt-0.5 size-5 shrink-0 text-muted-foreground motion-safe:animate-spin"
            />
            <CircleAlert v-if="outgoing.status === 'failed'" class="mt-0.5 size-5 shrink-0" />
            <CircleCheck v-if="outgoing.status === 'done'" class="mt-0.5 size-5 shrink-0" />
            {{ describeOutgoing(outgoing) }}
          </p>
        </FileRow>
      </section>

      <section v-if="showsReceiving" class="grid content-start gap-5 p-6" aria-labelledby="receive-title">
        <h2 id="receive-title" tabindex="-1" class="text-lg outline-none font-semibold">
          {{ connected ? texts.receiveFile : texts.filesToSave }}
        </h2>
        <FileRow v-if="unfinishedIncoming" :name="unfinishedIncoming.name" :size="unfinishedIncoming.size">
          <Progress
            v-if="unfinishedIncoming.status === 'receiving'"
            :aria-label="texts.receiveProgress"
            :model-value="percent(unfinishedIncoming.receivedBytes, unfinishedIncoming.size)"
          />
          <p class="flex gap-1.5" :class="{ 'text-destructive': unfinishedIncoming.status === 'failed' }">
            <CircleAlert v-if="unfinishedIncoming.status === 'failed'" class="mt-0.5 size-5 shrink-0" />
            {{ describeIncoming(unfinishedIncoming) }}
          </p>
          <div v-if="unfinishedIncoming.status === 'offered'" class="flex flex-wrap gap-2">
            <Button @click="emit('accept')">{{ texts.acceptFile }}</Button>
            <Button variant="outline" @click="emit('decline')">{{ texts.declineFile }}</Button>
          </div>
        </FileRow>
        <ReceivedFileList
          v-if="files.length > 0"
          :files="files"
          :is-main-action="!mainActionElsewhere && incoming?.status !== 'offered'"
          @saved="(id) => emit('saved', id)"
        />
        <p v-if="!unfinishedIncoming && files.length === 0" class="text-muted-foreground">{{ texts.nothingReceived }}</p>
      </section>
    </div>
  </Card>
</template>
