<script setup lang="ts">
import { computed, useTemplateRef, watch } from "vue";
import QrCode from "./QrCode.vue";
import { createCodeLink } from "./codeLink";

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
    <h2 id="own-code-title">Mã của máy này</h2>
    <dl class="code">
      <dt>ID</dt>
      <dd>{{ roomId }}</dd>
      <dt>Password</dt>
      <dd>{{ password }}</dd>
    </dl>
    <p v-if="notice" role="status">{{ notice }}</p>
    <QrCode :text="codeLink" label="Mã QR của máy này" />
    <p>Quét bằng app Camera trên điện thoại kia.</p>
    <div class="actions code-actions">
      <button :disabled="reconnecting" @click="emit('newCode')">Lấy mã mới</button>
      <span v-if="reconnecting" role="status">Đang kết nối lại…</span>
    </div>
  </section>

  <section aria-labelledby="join-title">
    <h2 id="join-title">Nhập mã của máy kia</h2>
    <form @submit.prevent="submit">
      <label>
        ID
        <input v-model="typedRoomId" :disabled="waiting" inputmode="numeric" autocomplete="off" required />
      </label>
      <label>
        Password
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
      <p v-if="waiting" role="status">Đang chờ máy kia chấp nhận. Người kia cần mở trang Instasend để chấp nhận.</p>
      <button v-if="waiting" type="button" @click="emit('newCode')">Hủy</button>
      <button v-else class="primary" :disabled="reconnecting">Kết nối</button>
    </form>
  </section>
</template>
