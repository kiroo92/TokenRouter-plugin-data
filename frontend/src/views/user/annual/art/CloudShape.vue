<template>
  <g class="cloud" :style="{ '--t': `${seconds}s` }">
    <path
      :transform="`translate(${x} ${y}) scale(${scale})`"
      d="M20 60a20 20 0 0 1 2-40a34 34 0 0 1 62-6a26 26 0 0 1 38 22a12 12 0 0 1 -4 24z"
      :fill="color"
      :opacity="opacity"
    />
  </g>
</template>
<script setup lang="ts">
// CloudShape.vue is one flat cloud that slowly drifts sideways.
withDefaults(
  defineProps<{
    x: number
    y: number
    scale: number
    color: string
    opacity?: number
    seconds?: number
  }>(),
  { opacity: 1, seconds: 26 },
)
</script>
