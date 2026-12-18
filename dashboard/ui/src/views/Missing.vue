<script setup lang="ts">
import { t } from '../lib/i18n'
import Empty from '../parts/Empty.vue'
</script>

<template>
  <Empty class="card" state="failed" :title="t('status.404')">
    <RouterLink class="more" to="/">{{ t('error.back') }}</RouterLink>
  </Empty>
</template>
