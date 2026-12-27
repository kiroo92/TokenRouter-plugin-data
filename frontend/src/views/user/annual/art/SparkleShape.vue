<template>
  <path
    class="twinkle"
    :style="{ '--d': `${delay}s` }"
    :d="`M${x} ${y - size}Q${x} ${y} ${x + size} ${y}Q${x} ${y} ${x} ${y + size}Q${x} ${y} ${x - size} ${y}Q${x} ${y} ${x} ${y - size}Z`"
    :fill="color"
  />
</template>
<script setup lang="ts">
// SparkleShape.vue is one flat four-point star that twinkles in the night scenes.
defineProps<{ x: number; y: number; size: number; color: string; delay: number }>()
</script>
