<script setup lang="ts">
import { MButton } from '@getcortexlabs/mavis-web'
import { useRoute, useRouter } from 'vue-router'
import { t } from '../lib/i18n'

const props = withDefaults(defineProps<{ next?: string; param?: string }>(), { param: 'cursor' })
const route = useRoute()
const router = useRouter()
function go(value?: string) {
  router.push({ query: { ...route.query, [props.param]: value } })
  window.scrollTo(0, 0)
}
</script>

<template>
  <div v-if="next || route.query[param]" class="toolbar pager">
    <MButton v-if="route.query[param]" variant="secondary" @click="go()">{{ t('pager.first') }}</MButton>
    <MButton v-if="next" @click="go(next)">{{ t('pager.next') }}</MButton>
  </div>
</template>

<style scoped>
.pager { justify-content: flex-end; }
</style>
