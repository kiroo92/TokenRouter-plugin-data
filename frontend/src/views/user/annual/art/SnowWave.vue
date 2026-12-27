<template>
  <g class="drift" :style="{ '--len': `${length}px`, '--t': `${seconds}s` }">
    <path v-if="outline" :d="crest" fill="none" :stroke="color" stroke-width="4" />
    <path v-else :d="`${crest}V${height + 60}H${-length}Z`" :fill="color" />
  </g>
</template>
<script setup lang="ts">
import { computed } from 'vue'

// SnowWave.vue draws a periodic snow or water edge. It extends one wavelength
// beyond the canvas so the drift can repeat without a seam.
const props = withDefaults(
  defineProps<{
    width: number
    height: number
    y: number
    color: string
    amplitude?: number
    length?: number
    seconds?: number
    outline?: boolean
  }>(),
  { amplitude: 18, length: 360, seconds: 12, outline: false },
)

const crest = computed(() => {
  const { y, amplitude, length, width } = props
  let d = `M${-length} ${y}q${length / 4} ${-amplitude} ${length / 2} 0`
  for (let x = -length / 2; x < width + length; x += length / 2) d += `t${length / 2} 0`
  return d
})
</script>
