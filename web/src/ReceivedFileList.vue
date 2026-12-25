<script setup lang="ts">
import { formatSize, texts } from "./texts";
import type { ReceivedFile } from "./transfer/receivedFiles";

defineProps<{ files: ReceivedFile[] }>();
const emit = defineEmits<{ saved: [id: number] }>();
</script>

<template>
  <section aria-labelledby="files-title">
    <h2 id="files-title">{{ texts.filesToSave }}</h2>
    <ul>
      <li v-for="file in files" :key="file.id" class="file">
        <p class="file-name">{{ file.name }} ({{ formatSize(file.size) }})</p>
        <div class="actions">
          <a class="button primary" :href="file.url" :download="file.name" :aria-label="texts.downloadNamed(file.name)">{{ texts.download }}</a>
          <button :aria-label="texts.savedNamed(file.name)" @click="emit('saved', file.id)">{{ texts.saved }}</button>
        </div>
      </li>
    </ul>
  </section>
</template>
