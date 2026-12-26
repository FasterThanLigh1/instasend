<script setup lang="ts">
import { CircleAlert, Laptop, Monitor, MonitorSmartphone, Smartphone, Tablet } from "@lucide/vue";
import { useTemplateRef, watch, type Component } from "vue";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import type { DeviceType } from "./deviceType";
import { restoreFocus } from "./restoreFocus";
import { formatRoomId } from "./roomId";
import type { Device } from "./signaling";
import { describeDevice, describeDeviceType, texts } from "./texts";

const props = defineProps<{ devices: Device[]; reconnecting: boolean; error: string }>();
const emit = defineEmits<{ choose: [device: Device] }>();

const ICONS: Partial<Record<DeviceType, Component>> = {
  iphone: Smartphone,
  android: Smartphone,
  ipad: Tablet,
  mac: Laptop,
  windows: Monitor,
  linux: Monitor,
};

watch(() => props.devices, () => restoreFocus("nearby-title"));

// On a phone the list can be out of view when the answer comes.
const errorMessage = useTemplateRef("error-message");
watch(errorMessage, (alert) => alert?.$el.scrollIntoView({ block: "nearest" }));
</script>

<template>
  <section class="grid gap-4 p-6" aria-labelledby="nearby-title">
    <h2 id="nearby-title" tabindex="-1" class="text-lg font-semibold outline-none">{{ texts.nearbyDevices }}</h2>
    <Alert v-if="error" ref="error-message" variant="destructive">
      <CircleAlert />
      <AlertDescription>{{ error }}</AlertDescription>
    </Alert>
    <ul v-if="devices.length > 0" class="grid gap-2">
      <li v-for="device in devices" :key="device.roomId">
        <Button
          variant="outline"
          class="w-full justify-start"
          :disabled="reconnecting"
          :aria-label="texts.connectTo(describeDevice(device))"
          @click="emit('choose', device)"
        >
          <component :is="ICONS[device.deviceType] ?? MonitorSmartphone" />
          {{ describeDeviceType(device.deviceType) }}
          <span class="ml-auto font-mono">{{ formatRoomId(device.roomId) }}</span>
        </Button>
      </li>
    </ul>
    <p v-else class="text-muted-foreground">{{ texts.noNearbyDevices }}</p>
  </section>
</template>
