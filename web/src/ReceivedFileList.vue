<script setup lang="ts">
import { Check, CircleCheck, Download } from "@lucide/vue";
import { Button } from "@/components/ui/button";
import FileRow from "./FileRow.vue";
import { texts } from "./texts";
import type { ReceivedFile } from "./transfer/receivedFiles";

defineProps<{ files: ReceivedFile[]; isMainAction: boolean }>();
const emit = defineEmits<{ saved: [id: number] }>();
</script>

<template>
  <ul class="grid gap-6">
    <li v-for="file in files" :key="file.id">
      <FileRow :name="file.name" :size="file.size">
        <p class="flex items-center gap-1.5 text-success"><CircleCheck class="size-5" />{{ texts.received }}</p>
        <div class="flex flex-wrap gap-2">
          <Button
            as="a"
            :variant="isMainAction ? 'default' : 'outline'"
            :href="file.url"
            :download="file.name"
            :aria-label="texts.downloadNamed(file.name)"
          >
            <Download />{{ texts.download }}
          </Button>
          <Button variant="outline" :aria-label="texts.savedNamed(file.name)" @click="emit('saved', file.id)">
            <Check />{{ texts.saved }}
          </Button>
        </div>
      </FileRow>
    </li>
  </ul>
</template>
