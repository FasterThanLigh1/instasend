<script lang="ts">
import { ref } from "vue";

// Kept outside the component, so typed values survive when the form is replaced by another screen.
const typedRoomId = ref("");
const typedPassword = ref("");
</script>

<script setup lang="ts">
defineProps<{
  roomId: string;
  password: string;
  notice: string;
  reconnecting: boolean;
  waiting: boolean;
  error: string;
}>();
const emit = defineEmits<{ join: [roomId: string, password: string]; newCode: [] }>();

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
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <p v-if="waiting" role="status">Đang chờ máy kia chấp nhận. Người kia cần mở trang Instasend để chấp nhận.</p>
      <button v-if="waiting" type="button" @click="emit('newCode')">Hủy</button>
      <button v-else class="primary" :disabled="reconnecting">Kết nối</button>
    </form>
  </section>
</template>
