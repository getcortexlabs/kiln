import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { boot } from './lib/boot'
import { states } from './lib/types'
import Overview from './views/Overview.vue'

const routes: RouteRecordRaw[] = [
  { path: '/', name: 'overview', component: Overview, meta: { title: 'nav.overview' } },
  { path: '/jobs', redirect: '/jobs/enqueued' },
  { path: `/jobs/:state(${states.join('|')})`, name: 'jobs', component: () => import('./views/Jobs.vue'), meta: { title: 'nav.jobs' } },
  { path: '/jobs/:id(\\d+)', name: 'job', component: () => import('./views/Job.vue'), meta: { title: 'nav.jobs' } },
  { path: '/retries', name: 'retries', component: () => import('./views/Retries.vue'), meta: { title: 'nav.retries' } },
  { path: '/recurring', name: 'recurring', component: () => import('./views/Recurring.vue'), meta: { title: 'nav.recurring' } },
  { path: '/queues', name: 'queues', component: () => import('./views/Queues.vue'), meta: { title: 'nav.queues' } },
  { path: '/servers', name: 'servers', component: () => import('./views/Servers.vue'), meta: { title: 'nav.servers' } },
  { path: '/batches', name: 'batches', component: () => import('./views/Batches.vue'), meta: { title: 'nav.batches' } },
  { path: '/batches/:id(\\d+)', name: 'batch', component: () => import('./views/Batch.vue'), meta: { title: 'nav.batches' } },
  { path: '/:rest(.*)*', name: 'missing', component: () => import('./views/Missing.vue'), meta: { title: 'status.404' } },
]

if (boot.limits)
  routes.splice(-1, 0, { path: '/limits', name: 'limits', component: () => import('./views/Limits.vue'), meta: { title: 'nav.limits' } })

export const router = createRouter({
  history: createWebHistory(`${boot.prefix}/`),
  routes,
  scrollBehavior: (to, from, saved) => saved ?? (to.path === from.path ? false : { top: 0 }),
})
