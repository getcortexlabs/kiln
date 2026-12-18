<script setup lang="ts">
import { ago, full } from '../lib/format'

defineProps<{ at?: string }>()
</script>

<template>
  <time v-if="at" class="num" :datetime="at" :title="full(at)">{{ ago(at) }}</time>
  <span v-else class="dim">—</span>
</template>
