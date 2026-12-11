<template>
  <div class="max-w-2xl">
    <div class="flex items-center justify-between mb-6">
      <PageHeader title="Edit Pipeline" />
      <AppButton variant="secondary" @click="handleTrigger" :loading="triggering"> Trigger Now </AppButton>
    </div>

    <AppCard>
      <div v-if="loadingPipeline" class="py-8 text-center text-muted-foreground">Loading...</div>
      <form v-else class="space-y-4" @submit.prevent="handleUpdate">
        <AppInput v-model="form.name" label="Name" id="name" />

        <div class="flex items-center gap-3">
          <label class="text-sm font-medium text-foreground">Enabled</label>
          <input
            type="checkbox"
            v-model="form.enabled"
            class="rounded border-input text-brand focus:ring-ring"
            aria-label="Pipeline enabled"
          />
        </div>

        <ScheduleInput v-model="form.schedule" :presets="SYNC_PRESETS" label="Schedule" />

        <div class="border-t border-border pt-4">
          <div class="flex items-center justify-between mb-3">
            <h3 class="text-sm font-medium text-foreground">Steps</h3>
            <AppButton size="sm" variant="secondary" @click="addStep">Add Step</AppButton>
          </div>
          <div v-for="(step, i) in form.steps" :key="i" class="mb-4 p-3 rounded-md border border-border">
            <div class="flex flex-wrap gap-3 items-end">
              <div class="flex-1 min-w-[10rem]">
                <label class="block text-xs text-muted-foreground mb-1">Provider</label>
                <Select v-model="step.source_type">
                  <SelectTrigger class="w-full" aria-label="Provider">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="carddav">CardDAV</SelectItem>
                    <SelectItem value="google">Google</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div class="flex-1 min-w-[14rem]">
                <label class="block text-xs text-muted-foreground mb-1">Direction</label>
                <Select v-model="step.direction">
                  <SelectTrigger class="w-full" aria-label="Direction">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="import">
                      Import ({{ providerLabel(step.source_type) }} → ContactsHQ)
                    </SelectItem>
                    <SelectItem value="export">
                      Export (ContactsHQ → {{ providerLabel(step.source_type) }})
                    </SelectItem>
                    <SelectItem value="two_way">Two-way</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div class="flex-1 min-w-[12rem]">
                <label class="block text-xs text-muted-foreground mb-1">Conflict</label>
                <Select v-model="step.conflict_mode">
                  <SelectTrigger class="w-full" aria-label="Conflict mode">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="auto">Auto-merge (three-way)</SelectItem>
                    <SelectItem value="source_wins">{{ providerLabel(step.source_type) }} wins</SelectItem>
                    <SelectItem value="dest_wins">ContactsHQ wins</SelectItem>
                    <SelectItem value="skip">Skip on conflict</SelectItem>
                    <SelectItem value="manual">Always ask me</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <button
                type="button"
                class="text-destructive hover:text-destructive/80 pb-2"
                aria-label="Remove step"
                @click="form.steps.splice(i, 1)"
              >
                <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M6 18L18 6M6 6l12 12"
                  />
                </svg>
              </button>
            </div>

            <CardDAVStepConfig
              v-if="step.source_type === 'carddav'"
              :index="i"
              side="src"
              v-model="step._src"
              :credentials="cardDAVCredentials"
              class="mt-3"
            />

            <GoogleStepConfig
              v-if="step.source_type === 'google'"
              :index="i"
              side="src"
              v-model="step._gsrc"
              :credentials="googleCredentials"
              class="mt-3"
            />
          </div>
        </div>

        <div class="flex justify-end gap-3 pt-4">
          <AppButton variant="secondary" @click="router.push({ name: 'pipeline-view', params: { id } })"
            >Cancel</AppButton
          >
          <AppButton type="submit" :loading="saving">Update</AppButton>
        </div>
      </form>
    </AppCard>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getPipeline, updatePipeline, triggerPipeline } from '@/api/pipelines'
import { listCredentials } from '@/api/credentials'
import type { PipelineStep, Credential } from '@/types'
import AppCard from '@/components/ui/AppCard.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import ScheduleInput from '@/components/ui/ScheduleInput.vue'
import { SYNC_PRESETS } from '@/utils/cron'
import { providerLabel } from '@/utils/pipeline'
import CardDAVStepConfig from './CardDAVStepConfig.vue'
import GoogleStepConfig from './GoogleStepConfig.vue'
import type { CardDAVConfig } from './CardDAVStepConfig.vue'
import type { GoogleConfig } from './GoogleStepConfig.vue'

// dest_type is always 'internal': a step moves contacts between one external provider
// and the internal address book.
interface StepFormItem {
  source_type: string
  conflict_mode: string
  direction: string
  _src: CardDAVConfig
  _gsrc: GoogleConfig
}

const route = useRoute()
const router = useRouter()
const id = route.params.id as string

const loadingPipeline = ref(true)
const saving = ref(false)
const triggering = ref(false)
const cardDAVCredentials = ref<Credential[]>([])
const googleCredentials = ref<Credential[]>([])

const form = reactive({
  name: '',
  enabled: true,
  schedule: '',
  steps: [] as StepFormItem[],
})

function emptyCardDAV(): CardDAVConfig {
  return { credential_id: '', endpoint: '', username: '', password: '', skip_tls_verify: false }
}

function emptyGoogle(): GoogleConfig {
  return { credential_id: '' }
}

function parseCardDAV(configJSON?: string): CardDAVConfig {
  if (!configJSON || configJSON === '{}') return emptyCardDAV()
  try {
    const parsed = JSON.parse(configJSON)
    return {
      credential_id: parsed.credential_id ?? '',
      endpoint: parsed.endpoint ?? '',
      username: parsed.username ?? '',
      password: parsed.password ?? '',
      skip_tls_verify: parsed.skip_tls_verify ?? false,
    }
  } catch {
    return emptyCardDAV()
  }
}

function parseGoogle(configJSON?: string): GoogleConfig {
  if (!configJSON || configJSON === '{}') return emptyGoogle()
  try {
    const parsed = JSON.parse(configJSON)
    return { credential_id: parsed.credential_id ?? '' }
  } catch {
    return emptyGoogle()
  }
}

function stepToFormItem(step: PipelineStep): StepFormItem {
  return {
    source_type: step.source_type,
    conflict_mode: step.conflict_mode,
    direction: step.direction ?? 'import',
    _src: parseCardDAV(step.source_config),
    _gsrc: parseGoogle(step.source_config),
  }
}

function addStep() {
  form.steps.push({
    source_type: 'carddav',
    conflict_mode: 'auto',
    direction: 'import',
    _src: emptyCardDAV(),
    _gsrc: emptyGoogle(),
  })
}

function buildStepConfig(cfg: CardDAVConfig): string {
  if (cfg.credential_id) {
    return JSON.stringify({ credential_id: cfg.credential_id })
  }
  return JSON.stringify({
    endpoint: cfg.endpoint,
    username: cfg.username,
    password: cfg.password,
    skip_tls_verify: cfg.skip_tls_verify,
  })
}

function buildGoogleConfig(cfg: GoogleConfig): string {
  return JSON.stringify({ credential_id: cfg.credential_id })
}

function buildSteps(): PipelineStep[] {
  return form.steps.map((s) => ({
    source_type: s.source_type,
    dest_type: 'internal',
    conflict_mode: s.conflict_mode as PipelineStep['conflict_mode'],
    direction: s.direction as PipelineStep['direction'],
    source_config: s.source_type === 'google' ? buildGoogleConfig(s._gsrc) : buildStepConfig(s._src),
    dest_config: '{}',
  }))
}

onMounted(async () => {
  try {
    const [pipelineRes, cardDAVRes, googleRes] = await Promise.allSettled([
      getPipeline(id),
      listCredentials({ type: 'carddav' }),
      listCredentials({ type: 'google' }),
    ])
    if (pipelineRes.status === 'fulfilled') {
      const data = pipelineRes.value.data
      form.name = data.name
      form.enabled = data.enabled
      form.schedule = data.schedule
      form.steps = (data.steps ?? []).map(stepToFormItem)
    }
    if (cardDAVRes.status === 'fulfilled') {
      cardDAVCredentials.value = cardDAVRes.value.data.credentials ?? []
    }
    if (googleRes.status === 'fulfilled') {
      googleCredentials.value = googleRes.value.data.credentials ?? []
    }
  } finally {
    loadingPipeline.value = false
  }
})

async function handleUpdate() {
  saving.value = true
  try {
    await updatePipeline(id, { ...form, steps: buildSteps() })
    router.push({ name: 'pipeline-view', params: { id } })
  } finally {
    saving.value = false
  }
}

async function handleTrigger() {
  triggering.value = true
  try {
    await triggerPipeline(id)
  } finally {
    triggering.value = false
  }
}
</script>
