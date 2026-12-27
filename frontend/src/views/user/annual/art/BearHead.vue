<template>
  <g :transform="`translate(${x} ${y}) scale(${scale})`">
    <g class="breathe">
      <path :d="HEAD" :fill="COLOR.cream" />
      <path v-if="body" :d="BODY" :fill="COLOR.cream" />
      <path :d="CHIN" :fill="COLOR.ice" />
      <path :d="NOSE" :fill="COLOR.navy" />
      <path
        v-if="sleeping"
        :d="SLEEPING_EYE"
        fill="none"
        :stroke="COLOR.navy"
        stroke-width="14"
        stroke-linecap="round"
      />
      <ellipse v-else class="blink" cx="408" cy="460" rx="36" ry="29" :fill="COLOR.navy" />
    </g>
  </g>
</template>
<script setup lang="ts">
import { BODY, CHIN, COLOR, HEAD, NOSE, SLEEPING_EYE } from '@/components/annual/bear'

// BearHead.vue places the living bear in a scene. Positioning stays on the outer
// group so the breathing animation never overrides it.
defineProps<{ x: number; y: number; scale: number; body?: boolean; sleeping?: boolean }>()
</script>
