<script setup lang="ts">
import { computed } from 'vue'
import { hash, shapes } from '../lib/shapes'
import type { State } from '../lib/types'

const props = defineProps<{ state: State; seed: number | string; size?: number }>()
const shape = computed(() => shapes[hash(props.seed) % shapes.length])
const raw = computed(() => ['awaiting', 'scheduled', 'throttled', 'enqueued'].includes(props.state))
</script>

<template>
  <svg class="pot" :class="[`s-${state}`, { raw }]" viewBox="0 0 48 48" :width="size ?? 48" :height="size ?? 48" aria-hidden="true">
    <template v-if="state === 'deleted'">
      <path class="body" d="M8 37l6-13 8 4-3 10zM25 39l3-14 9 3-3 11zM17 19l5-8 6 5-5 6z" />
      <path class="ground" d="M5 42h38" />
    </template>
    <template v-else>
      <path class="body" :d="shape.body" />
      <path class="shade" :d="shape.body" />
      <path class="band" :d="`M4 ${shape.band[0]}q20 5 40 0V${shape.band[1]}q-20 5-40 0z`" />
      <path v-if="!raw" class="gloss" d="M15 22c-2 3-3 7-1 12" />
      <ellipse class="rim" :cx="shape.rim[0]" :cy="shape.rim[1]" :rx="shape.rim[2]" ry="2.6" />
      <path v-if="state === 'failed'" class="crack" d="M27 8l-4 10 6 4-5 8 4 4-2 9" />
    </template>
  </svg>
</template>

<style scoped>
.pot {
  display: block;
  overflow: visible;
  flex: none;
}
.body {
  fill: var(--s);
}
.raw .body {
  fill: var(--clay);
}
.shade {
  fill: none;
  stroke: rgb(0 0 0 / 0.12);
  stroke-width: 2;
}
.band {
  fill: rgb(255 255 255 / 0.28);
  clip-path: inset(0 12% 0 12%);
}
.raw .band {
  fill: var(--s);
  opacity: 0.85;
}
.rim {
  fill: color-mix(in srgb, var(--s) 55%, #1b1524);
}
.raw .rim {
  fill: var(--clay-dark);
}
.gloss {
  fill: none;
  stroke: rgb(255 255 255 / 0.6);
  stroke-width: 3;
  stroke-linecap: round;
}
.crack {
  fill: none;
  stroke: var(--panel);
  stroke-width: 2.4;
  stroke-linejoin: round;
}
.ground {
  stroke: var(--line-strong);
  stroke-width: 2;
  stroke-linecap: round;
}
</style>
