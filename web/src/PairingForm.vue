<script setup lang="ts">
import { computed, useTemplateRef, watch } from "vue";
import QrCode from "./QrCode.vue";
import { createCodeLink } from "./codeLink";
import { texts } from "./texts";

const props = defineProps<{
  roomId: string;
  password: string;
  notice: string;
  reconnecting: boolean;
  waiting: boolean;
  error: string;
}>();
const emit = defineEmits<{ join: [roomId: string, password: string]; newCode: [] }>();
const typedRoomId = defineModel<string>("typedRoomId", { required: true });
const typedPassword = defineModel<string>("typedPassword", { required: true });

const codeLink = computed(() =>
  createCodeLink(window.location.origin, { roomId: props.roomId, password: props.password }),
);

// On a phone the form is below the QR code, so an error after scanning would go unseen.
const errorMessage = useTemplateRef("error-message");
watch(errorMessage, (element) => element?.scrollIntoView({ block: "nearest" }));

function submit() {
  emit("join", typedRoomId.value.replace(/\s/g, ""), typedPassword.value.replace(/\s/g, "").toUpperCase());
}
</script>

<template>
  <section v-if="!waiting" aria-labelledby="own-code-title">
    <h2 id="own-code-title">{{ texts.ownCode }}</h2>
    <dl class="code">
      <dt>{{ texts.id }}</dt>
      <dd>{{ roomId }}</dd>
      <dt>{{ texts.password }}</dt>
      <dd>{{ password }}</dd>
    </dl>
    <p v-if="notice" role="status">{{ notice }}</p>
    <QrCode :text="codeLink" :label="texts.ownQrCode" />
    <p>{{ texts.scanWithCamera }}</p>
    <div class="actions code-actions">
      <button :disabled="reconnecting" @click="emit('newCode')">{{ texts.getNewCode }}</button>
      <span v-if="reconnecting" role="status">{{ texts.reconnecting }}</span>
    </div>
  </section>

  <section aria-labelledby="join-title">
    <h2 id="join-title">{{ texts.enterOtherCode }}</h2>
    <form @submit.prevent="submit">
      <label>
        {{ texts.id }}
        <input v-model="typedRoomId" :disabled="waiting" inputmode="numeric" autocomplete="off" required />
      </label>
      <label>
        {{ texts.password }}
        <input
          v-model="typedPassword"
          :disabled="waiting"
          autocomplete="off"
          autocapitalize="characters"
          autocorrect="off"
          spellcheck="false"
          required
        />
      </label>
      <p v-if="error" ref="error-message" class="error" role="alert">{{ error }}</p>
      <p v-if="waiting" role="status">{{ texts.waitingForHost }}</p>
      <button v-if="waiting" type="button" @click="emit('newCode')">{{ texts.cancel }}</button>
      <button v-else class="primary" :disabled="reconnecting">{{ texts.connect }}</button>
    </form>
  </section>
</template>
