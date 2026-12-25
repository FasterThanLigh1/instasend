<script setup lang="ts">
import { FileIcon } from "@lucide/vue";
import { formatSize } from "./texts";

defineProps<{ name: string; size: number }>();
</script>

<template>
  <div class="flex gap-3">
    <FileIcon class="mt-0.5 size-5 shrink-0 text-muted-foreground" />
    <div class="grid min-w-0 flex-1 gap-2">
      <p class="font-medium wrap-anywhere">
        {{ name }} <span class="font-normal whitespace-nowrap text-muted-foreground">{{ formatSize(size) }}</span>
      </p>
      <slot />
    </div>
  </div>
</template>
