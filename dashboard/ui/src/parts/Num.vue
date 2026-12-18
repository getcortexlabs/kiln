<script setup lang="ts">
import { MNumberFlow } from '@getcortexlabs/mavis-web'
import { boot } from '../lib/boot'
import { calm } from '../lib/motion'

defineProps<{ value: number; format?: (n: number) => string }>()
</script>

<template>
  <MNumberFlow class="num roll" :value="value" :locale="boot.lang" :format-value="format"
    :duration="520" :bounce=".12" :animated="!calm()" />
</template>

<style scoped>
.roll {
  display: inline-block !important;
  font: inherit !important;
  color: inherit !important;
  letter-spacing: inherit !important;
  font-variant-numeric: tabular-nums !important;
}
</style>
