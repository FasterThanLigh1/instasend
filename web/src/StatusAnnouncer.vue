<script setup lang="ts">
import { computed } from "vue";
import { describeIncoming, describeOutgoing } from "./texts";
import type { IncomingFile } from "./transfer/receiver";
import type { OutgoingFile } from "./transfer/sender";

const props = defineProps<{ connection: string; outgoing: OutgoingFile | null; incoming: IncomingFile | null }>();

// A changing percentage would be read out again and again.
const sending = computed(() =>
  props.outgoing && props.outgoing.status !== "sending" ? `${props.outgoing.name}: ${describeOutgoing(props.outgoing)}` : "",
);
const receiving = computed(() =>
  props.incoming && props.incoming.status !== "receiving"
    ? `${props.incoming.name}: ${describeIncoming(props.incoming)}`
    : "",
);
</script>

<!-- Always on the page: screen readers often skip a status that appears together with its text. -->
<template>
  <div class="sr-only">
    <p role="status">{{ connection }}</p>
    <p role="status">{{ sending }}</p>
    <p role="status">{{ receiving }}</p>
  </div>
</template>
