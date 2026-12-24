<script setup lang="ts">
import { formatSize } from "./texts";
import type { ReceivedFile } from "./transfer/receivedFiles";

defineProps<{ files: ReceivedFile[] }>();
const emit = defineEmits<{ saved: [id: number] }>();
</script>

<template>
  <section aria-labelledby="files-title">
    <h2 id="files-title">File chờ lưu</h2>
    <ul>
      <li v-for="file in files" :key="file.id" class="file">
        <p class="file-name">{{ file.name }} ({{ formatSize(file.size) }})</p>
        <div class="actions">
          <a class="button primary" :href="file.url" :download="file.name" :aria-label="`Tải về ${file.name}`">Tải về</a>
          <button :aria-label="`Đã lưu ${file.name}, xóa khỏi trang`" @click="emit('saved', file.id)">Đã lưu</button>
        </div>
      </li>
    </ul>
  </section>
</template>
