<template>
  <span>{{ format(shown) }}</span>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

// CountUp.vue rolls a figure up from zero after its scene arrives. Readers who
// prefer reduced motion, and environments without media queries, see the final
// value immediately.
const props = defineProps<{ value: number; format: (value: number) => string }>()

const still = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? true
const shown = ref(still ? props.value : 0)
let frame = 0

onMounted(() => {
  if (still) return
  const start = performance.now() + 450
  const tick = (now: number) => {
    const progress = Math.min(Math.max((now - start) / 1500, 0), 1)
    shown.value = props.value * (1 - (1 - progress) ** 4)
    if (progress < 1) frame = requestAnimationFrame(tick)
  }
  frame = requestAnimationFrame(tick)
})
onBeforeUnmount(() => cancelAnimationFrame(frame))
</script>
