<script setup lang="ts">
import { encode } from "uqr";
import { computed } from "vue";

/** Scanners need this much white around the code. */
const QUIET_ZONE_MODULES = 4;

const props = defineProps<{ text: string; label: string }>();

const qrCode = computed(() => encode(props.text, { ecc: "M", border: QUIET_ZONE_MODULES }));
const darkModules = computed(() =>
  qrCode.value.data
    .flatMap((row, y) => row.map((isDark, x) => (isDark ? `M${x} ${y}h1v1h-1z` : "")))
    .join(""),
);
</script>

<template>
  <svg
    class="size-48 rounded-lg bg-qr-light fill-qr-dark"
    shape-rendering="crispEdges"
    role="img"
    :aria-label="label"
    :viewBox="`0 0 ${qrCode.size} ${qrCode.size}`"
  >
    <path :d="darkModules" />
  </svg>
</template>
