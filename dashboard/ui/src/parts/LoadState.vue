<script setup lang="ts">
import { MAlert, MSkeleton } from '@getcortexlabs/mavis-web'
import type { ApiError } from '../lib/api'
import { t } from '../lib/i18n'

defineProps<{ error?: ApiError; loading: boolean }>()
</script>

<template>
  <MAlert v-if="error" tone="error" :title="t(error.status ? 'status.' + error.status : 'live.lost')" :description="error.message" announce />
  <MSkeleton v-else-if="loading" :height="156" radius="lg" />
</template>
