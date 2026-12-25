<script lang="ts">
import { ref } from "vue";

// Kept outside the component, so typed values survive when the form is replaced by another screen.
const typedRoomId = ref("");
const typedPassword = ref("");
</script>

<script setup lang="ts">
defineProps<{ roomId: string; password: string; passwordChanged: boolean; waiting: boolean; error: string }>();
const emit = defineEmits<{ join: [roomId: string, password: string]; cancel: [] }>();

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
    <p v-if="passwordChanged" role="status">Password đã đổi vì có người nhập sai nhiều lần. Dùng password mới ở trên.</p>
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
      <p v-if="waiting" role="status">Đang chờ máy kia chấp nhận…</p>
      <button v-if="waiting" type="button" @click="emit('cancel')">Hủy</button>
      <button v-else class="primary">Kết nối</button>
    </form>
  </section>
</template>
