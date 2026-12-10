<template>
  <form class="space-y-8" novalidate @submit.prevent="handleSubmit">
    <!-- FR-022: the server's error envelope is one string; a rejected save shows
         that message in one alert at the top of the form, keeps every input, and
         the view moves focus here. -->
    <div
      v-if="serverError"
      ref="serverAlertRef"
      role="alert"
      tabindex="-1"
      class="rounded-lg border border-destructive/50 bg-destructive/10 px-4 py-3 text-sm text-foreground outline-none"
    >
      {{ serverError }}
    </div>

    <!-- ── Name ─────────────────────────────────────────────── -->
    <section>
      <h3 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">Name</h3>
      <div class="grid grid-cols-1 sm:grid-cols-12 gap-3 mb-3">
        <div class="sm:col-span-2">
          <AppInput v-model="form.name_prefix" label="Prefix" placeholder="Dr." id="name_prefix" />
        </div>
        <div class="sm:col-span-4">
          <AppInput v-model="form.first_name" label="First Name" placeholder="Jane" id="first_name" />
        </div>
        <div class="sm:col-span-2">
          <AppInput v-model="form.middle_name" label="Middle" id="middle_name" />
        </div>
        <div class="sm:col-span-4">
          <AppInput v-model="form.last_name" label="Last Name" placeholder="Doe" id="last_name" />
        </div>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <AppInput v-model="form.name_suffix" label="Suffix" placeholder="Jr., PhD" id="name_suffix" />
        <AppInput v-model="form.nickname" label="Nickname" id="nickname" />
      </div>
    </section>

    <!-- ── Contact: emails, phones, urls, ims — repeating rows ── -->
    <section>
      <h3 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">Contact</h3>
      <div class="space-y-4">
        <MultiFieldRow
          v-model="form.emails"
          label="Email"
          placeholder="name@example.com"
          input-type="email"
          :type-options="['work', 'home', 'other']"
          add-label="email"
          :errors="errors.emails"
          :id-prefix="'mf-row-emails'"
          @row-blur="(i) => onBlurRow('emails', i)"
        />
        <MultiFieldRow
          v-model="form.phones"
          label="Phone"
          placeholder="+1 234 567 8900"
          input-type="tel"
          :type-options="['mobile', 'work', 'home', 'fax', 'other']"
          add-label="phone"
          :errors="errors.phones"
          :id-prefix="'mf-row-phones'"
          @row-blur="(i) => onBlurRow('phones', i)"
        />
        <MultiFieldRow
          v-model="form.urls"
          label="Website"
          placeholder="https://example.com"
          input-type="url"
          :type-options="['work', 'home', 'other']"
          add-label="website"
          :errors="errors.urls"
          :id-prefix="'mf-row-urls'"
          @row-blur="(i) => onBlurRow('urls', i)"
        />
        <MultiFieldRow
          v-model="form.ims"
          label="Instant Messaging"
          placeholder="skype:username"
          add-label="IM"
          :errors="errors.ims"
          :id-prefix="'mf-row-ims'"
          @row-blur="(i) => onBlurRow('ims', i)"
        />
      </div>
    </section>

    <!-- ── Organization ──────────────────────────────────────── -->
    <section>
      <h3 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">Organization</h3>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-3">
        <AppInput v-model="form.org" label="Company" placeholder="Acme Inc." id="org" />
        <AppInput v-model="form.department" label="Department" placeholder="Engineering" id="department" />
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <AppInput v-model="form.title" label="Job Title" placeholder="Software Engineer" id="title" />
        <AppInput v-model="form.role" label="Role" id="role" />
      </div>
    </section>

    <!-- ── Address ───────────────────────────────────────────── -->
    <section>
      <div class="flex items-center justify-between mb-3">
        <h3 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider">Address</h3>
        <button type="button" class="text-sm text-brand hover:text-brand/80 font-medium" @click="addAddress">
          + Add address
        </button>
      </div>

      <div v-if="form.addresses.length === 0" class="text-sm text-muted-foreground italic">No addresses</div>

      <div
        v-for="(addr, i) in form.addresses"
        :key="i"
        class="border border-border rounded-lg p-4 mb-3 space-y-3 relative"
      >
        <button
          type="button"
          class="absolute top-3 right-3 text-muted-foreground hover:text-foreground transition-colors"
          :aria-label="`Remove address ${i + 1}`"
          @click="removeAddress(i)"
        >
          <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-foreground mb-1">Type</label>
            <select
              v-model="addr.type"
              aria-label="Address type"
              class="block w-full rounded-md border border-input bg-background text-foreground focus:border-ring focus:ring-ring sm:text-sm px-3 py-2"
            >
              <option value="">—</option>
              <option value="work">Work</option>
              <option value="home">Home</option>
              <option value="other">Other</option>
            </select>
          </div>
          <AppInput v-model="addr.street" label="Street" :id="`addr_street_${i}`" />
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <AppInput v-model="addr.city" label="City" :id="`addr_city_${i}`" />
          <AppInput v-model="addr.region" label="State / Region" :id="`addr_region_${i}`" />
          <AppInput v-model="addr.postal_code" label="Postal Code" :id="`addr_zip_${i}`" />
        </div>
        <AppInput v-model="addr.country" label="Country" :id="`addr_country_${i}`" />
      </div>
    </section>

    <!-- ── Notes and tags ────────────────────────────────────── -->
    <section>
      <h3 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
        Notes and Tags
      </h3>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-3">
        <AppInput v-model="form.bday" label="Birthday" type="date" id="bday" />
        <AppInput v-model="form.anniversary" label="Anniversary" type="date" id="anniversary" />
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-3">
        <div>
          <label for="gender" class="block text-sm font-medium text-foreground mb-1">Gender</label>
          <select
            id="gender"
            v-model="form.gender"
            class="block w-full rounded-md border border-input bg-background text-foreground focus:border-ring focus:ring-ring sm:text-sm px-3 py-2"
          >
            <option value="">—</option>
            <option value="M">Male</option>
            <option value="F">Female</option>
            <option value="N">Neutral / non-binary</option>
            <option value="O">Other</option>
          </select>
        </div>
        <AppInput v-model="form.tz" label="Time Zone" placeholder="America/New_York" id="tz" />
      </div>
      <div class="mb-3">
        <label for="note" class="block text-sm font-medium text-foreground mb-1">Note</label>
        <Textarea id="note" v-model="form.note" rows="3" placeholder="Notes..." />
      </div>
      <div>
        <label for="categories" class="block text-sm font-medium text-foreground mb-1">
          Categories
          <span class="text-muted-foreground font-normal">(comma-separated)</span>
        </label>
        <input
          id="categories"
          type="text"
          :value="form.categories.join(', ')"
          placeholder="friend, colleague, vip"
          class="block w-full rounded-md border border-input bg-background text-foreground placeholder:text-muted-foreground focus:border-ring focus:ring-ring sm:text-sm px-3 py-2"
          @input="updateCategories(($event.target as HTMLInputElement).value)"
        />
      </div>
    </section>

    <!-- ── Actions: a sticky footer with Cancel and Save; no
         danger-coloured control on this page (the diagram's rule). ── -->
    <div
      class="sticky bottom-0 -mx-6 -mb-6 px-6 py-4 bg-background/95 backdrop-blur border-t border-border flex justify-end gap-3"
    >
      <AppButton variant="secondary" @click="$emit('cancel')">Cancel</AppButton>
      <AppButton type="submit" :loading="loading">{{ submitLabel }}</AppButton>
    </div>
  </form>
</template>

<script setup lang="ts">
import { nextTick, reactive, ref, watchEffect } from 'vue'
import { Textarea } from '@/components/ui/textarea'
import AppInput from '@/components/ui/AppInput.vue'
import AppButton from '@/components/ui/AppButton.vue'
import MultiFieldRow from '@/components/contacts/MultiFieldRow.vue'
import type { Contact, ContactFormData, ContactFieldsPayload } from '@/types'
import { toFieldsPayload, formFromContact, emptyForm } from '@/utils/contact-form'
import { emailShapeError, rowValueError, urlShapeError } from './form-rules'

const props = withDefaults(
  defineProps<{
    initial?: Partial<Contact>
    submitLabel?: string
    loading?: boolean
    /** The server's message from a rejected save (FR-022): one alert, inputs kept. */
    serverError?: string
  }>(),
  {
    submitLabel: 'Save',
    loading: false,
    serverError: '',
  },
)

const emit = defineEmits<{
  submit: []
  cancel: []
}>()

const form = reactive<ContactFormData>(emptyForm())

const serverAlertRef = ref<HTMLElement | null>(null)

// A rejected save moves focus to the alert once it renders.
watchEffect(() => {
  if (props.serverError) {
    void nextTick().then(() => serverAlertRef.value?.focus())
  }
})

watchEffect(() => {
  if (props.initial) {
    Object.assign(form, formFromContact(props.initial))
  }
})

// ── Validation (FR-022): checked on blur, and all rows on submit. ──
const errors = reactive<{
  emails: Record<number, string>
  phones: Record<number, string>
  urls: Record<number, string>
  ims: Record<number, string>
}>({
  emails: {},
  phones: {},
  urls: {},
  ims: {},
})

type RowSection = keyof typeof errors

const ROW_RULES: Record<RowSection, ((value: string) => string) | null> = {
  emails: emailShapeError,
  phones: null,
  urls: urlShapeError,
  ims: null,
}

function rowError(section: RowSection, i: number): string {
  const rows = form[section]
  const rule = ROW_RULES[section]
  const shape = rule ? rule(rows[i].value) : ''
  if (shape) return shape
  return rowValueError(rows[i], rows.length === 1)
}

function onBlurRow(section: RowSection, i: number) {
  errors[section] = { ...errors[section], [i]: rowError(section, i) }
}

function clearSectionErrors(section: RowSection) {
  errors[section] = {}
}

/** Validates every row; on failure the first error text is reported and the
 *  submit is refused. Returns the first error, or '' when valid. */
function validate(): string {
  let first = ''
  for (const section of Object.keys(errors) as RowSection[]) {
    const next: Record<number, string> = {}
    form[section].forEach((_row, i) => {
      const message = rowError(section, i)
      if (message) {
        next[i] = message
        if (!first) first = message
      }
    })
    errors[section] = next
  }
  return first
}

function handleSubmit() {
  if (validate()) {
    // Focus the first invalid row's input: the browser's own report is
    // suppressed (novalidate), so the form must point the way itself.
    const firstSection = (Object.keys(errors) as RowSection[]).find((s) => Object.keys(errors[s]).length > 0)
    if (firstSection !== undefined) {
      const firstIndex = Number(Object.keys(errors[firstSection])[0])
      void nextTick(() => {
        document.getElementById(`mf-row-${firstSection}-row-${firstIndex}`)?.focus()
      })
    }
    return
  }
  emit('submit')
}

// ── Dirty tracking (FR-023): a snapshot at load, compared on demand. ──
let baseline = ''

function snapshot(): string {
  // Categories are normalised on the way in, so the comparison sees the value
  // the payload would carry, not the split/join round-trip.
  return JSON.stringify(form)
}

function markPristine() {
  baseline = snapshot()
}

watchEffect(() => {
  if (props.initial) {
    // the form data was just replaced; re-baseline after the reactive settle
    void nextTick().then(markPristine)
  }
})

function isDirty(): boolean {
  return snapshot() !== baseline
}

function addAddress() {
  form.addresses.push({ street: '', city: '', region: '', postal_code: '', country: '', type: '' })
}

function removeAddress(i: number) {
  form.addresses.splice(i, 1)
}

function updateCategories(raw: string) {
  form.categories = raw
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
}

/** Returns the structured payload the API merges into the stored vCard. */
function getFieldsPayload(): { fields: ContactFieldsPayload } {
  return { fields: toFieldsPayload(form) }
}

/** Restores a draft (FR-023): the form data is applied as-is, and the baseline
 *  stays the server's copy — a restored draft is dirty by definition. */
function applyFormData(data: ContactFormData) {
  Object.assign(form, JSON.parse(JSON.stringify(data)) as ContactFormData)
}

defineExpose({
  form,
  getFieldsPayload,
  isDirty,
  markPristine,
  validate,
  clearSectionErrors,
  applyFormData,
})
</script>
