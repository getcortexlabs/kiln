export const states = [
  'awaiting',
  'scheduled',
  'throttled',
  'enqueued',
  'processing',
  'succeeded',
  'failed',
  'deleted',
] as const

export type State = (typeof states)[number]

export type Counts = Record<State | 'retries', number> & { capped: boolean }

export interface Queue {
  name: string
  paused: boolean
  enqueued: number
  processing: number
  scheduled: number
  throttled: number
  latency_ms: number
}

export interface Server {
  id: string
  host?: string
  pid?: number
  version?: string
  queues: string[] | null
  kinds?: string[]
  workers: number
  running: number
  started_at?: string
  heartbeat_at: string
  heartbeat_age_ms: number
}

export interface Overview {
  counts: Counts
  servers: number
  workers: number
  running: number
  queues: number
  paused_queues: number
  recurring: number
  kinds: string[]
  queue_list: Queue[]
  server_list: Server[]
}

export interface Point {
  at: string
  succeeded: number
  failed: number
  deleted: number
  retried: number
}

export interface Series {
  step: number
  points: Point[]
}

export interface Entry {
  at: string
  state?: State
  attempt?: number
  reason?: string
  error?: string
  trace?: string
  server?: string
}

export interface Job {
  id: number
  state: State
  kind: string
  title?: string
  queue: string
  priority: number
  attempt: number
  max_attempts: number
  args: unknown
  meta?: unknown
  output?: unknown
  tags?: string[]
  server?: string
  timeout_ms?: number
  run_at?: string
  created_at?: string
  attempted_at?: string
  finalized_at?: string
  batch_id?: number
  after_batch?: number
  recurring_id?: string
  limit_key?: string
  parents?: number[]
  children?: number[]
  pending_deps?: number
  cancel_requested?: boolean
  progress?: number
  history?: Entry[]
}

export interface JobPage {
  state: State
  jobs: Job[]
  next?: string
}

export interface LogLine {
  seq: number
  attempt: number
  at: string
  text: string
}

export interface Logs {
  state: State
  progress: number
  lines: LogLine[]
}

export interface Recurring {
  id: string
  group?: string
  spec: string
  location: string
  kind: string
  queue: string
  args?: unknown
  paused: boolean
  next_run_at?: string
  last_run_at?: string
  last_job_id?: number
}

export interface Batch {
  id: number
  parent?: number
  description?: string
  meta?: unknown
  total: number
  nested?: number
  nested_finished?: number
  sealed: boolean
  finished: boolean
  counts: Partial<Record<State, number>>
  created_at?: string
  finished_at?: string
  nested_batches?: BatchPage
}

export interface BatchPage {
  batches: Batch[]
  next?: string
}

export interface Limit {
  key: string
  max: number
  rate: number
  per_ms: number
  burst: number
  active: number
  throttled: number
  reserved: number
  next_start?: string
}

export interface LimitPage {
  limits: Limit[]
  next?: string
}
