<script setup lang="ts">
import { CircleAlert, RefreshCw } from "@lucide/vue";
import { computed, useTemplateRef, watch } from "vue";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import NearbyDevices from "./NearbyDevices.vue";
import QrCode from "./QrCode.vue";
import { createCodeLink } from "./codeLink";
import { formatRoomId } from "./roomId";
import type { Device } from "./signaling";
import { texts } from "./texts";

const props = defineProps<{
  roomId: string;
  password: string;
  notice: string;
  nearbyDevices: Device[];
  nearbyError: string;
  reconnecting: boolean;
  error: string;
  codeIsWrong: boolean;
}>();
const emit = defineEmits<{ join: [roomId: string, password: string]; joinNearby: [device: Device]; newCode: [] }>();
const typedRoomId = defineModel<string>("typedRoomId", { required: true });
const typedPassword = defineModel<string>("typedPassword", { required: true });

const codeLink = computed(() =>
  createCodeLink(window.location.origin, { roomId: props.roomId, password: props.password }),
);

// On a phone the form is below the QR code, so an error after scanning would go unseen.
const errorMessage = useTemplateRef("error-message");
watch(errorMessage, (alert) => alert?.$el.scrollIntoView({ block: "nearest" }));

function submit() {
  emit("join", typedRoomId.value.replace(/\s/g, ""), typedPassword.value.replace(/\s/g, "").toUpperCase());
}
</script>

<template>
  <Card class="grid gap-0 md:min-h-116 divide-y py-0 text-base md:grid-cols-2 md:divide-x md:divide-y-0">
    <section class="grid content-start justify-items-center gap-5 p-6" aria-labelledby="own-code-title">
      <h2 id="own-code-title" class="justify-self-start text-lg font-semibold">{{ texts.ownCode }}</h2>
      <div class="grid justify-items-center gap-2">
        <QrCode :text="codeLink" :label="texts.ownQrCode" />
        <p class="text-center text-balance text-muted-foreground">{{ texts.scanWithCamera }}</p>
      </div>
      <dl class="grid w-full grid-cols-2 gap-4 text-center">
        <div>
          <dt class="text-muted-foreground">{{ texts.id }}</dt>
          <dd class="font-mono text-2xl font-semibold tracking-wider select-all">{{ formatRoomId(roomId) }}</dd>
        </div>
        <div>
          <dt class="text-muted-foreground">{{ texts.password }}</dt>
          <dd class="font-mono text-2xl font-semibold tracking-wider select-all">{{ password }}</dd>
        </div>
      </dl>
      <Alert v-if="notice">
        <CircleAlert />
        <AlertDescription>{{ notice }}</AlertDescription>
      </Alert>
      <Button variant="outline" class="w-full" :disabled="reconnecting" @click="emit('newCode')">
        <RefreshCw :class="{ 'motion-safe:animate-spin': reconnecting }" />
        {{ reconnecting ? texts.reconnecting : texts.getNewCode }}
      </Button>
    </section>

    <div class="grid content-start divide-y">
      <NearbyDevices
        :devices="nearbyDevices"
        :reconnecting="reconnecting"
        :error="nearbyError"
        @choose="(device) => emit('joinNearby', device)"
      />
      <section class="p-6" aria-labelledby="join-title">
        <h2 id="join-title" class="mb-5 text-lg font-semibold">{{ texts.enterOtherCode }}</h2>
        <form class="grid gap-5" @submit.prevent="submit">
          <div class="grid gap-2">
            <Label for="other-id" class="text-base">{{ texts.id }}</Label>
            <Input
              id="other-id"
              v-model="typedRoomId"
              inputmode="numeric"
              autocomplete="off"
              required
              :aria-invalid="codeIsWrong"
              :aria-describedby="error ? 'join-error' : undefined"
            />
          </div>
          <div class="grid gap-2">
            <Label for="other-password" class="text-base">{{ texts.password }}</Label>
            <Input
              id="other-password"
              v-model="typedPassword"
              autocomplete="off"
              autocapitalize="characters"
              autocorrect="off"
              spellcheck="false"
              required
              :aria-invalid="codeIsWrong"
              :aria-describedby="error ? 'join-error' : undefined"
            />
          </div>
          <Alert v-if="error" id="join-error" ref="error-message" variant="destructive">
            <CircleAlert />
            <AlertDescription>{{ error }}</AlertDescription>
          </Alert>
          <Button type="submit" :disabled="reconnecting">{{ texts.connect }}</Button>
        </form>
      </section>
    </div>
  </Card>
</template>
