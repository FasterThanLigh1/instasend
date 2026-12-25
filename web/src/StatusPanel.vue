<script setup lang="ts">
import { Card } from "@/components/ui/card";
</script>

<template>
  <Card class="min-h-80 md:min-h-116 items-center justify-center gap-5 px-6 py-10 text-center text-base">
    <slot />
  </Card>
</template>
