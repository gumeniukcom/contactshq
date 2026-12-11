<template>
  <div class="max-w-2xl">
    <PageHeader title="Create Contact" />
    <AppCard>
      <!-- The draft the leave guard or the tab-close guard wrote (FR-023):
           offered, not applied. -->
      <div
        v-if="draft"
        class="mb-4 rounded-lg border border-info/30 bg-info/10 px-4 py-3 text-sm text-foreground flex flex-wrap items-center justify-between gap-2"
      >
        <span> You have an unsaved draft from {{ formatDraftTime(draft.savedAt) }}. </span>
        <span class="flex gap-2">
          <AppButton size="sm" variant="secondary" @click="discardDraft">Discard</AppButton>
          <AppButton size="sm" @click="restoreDraft">Restore draft</AppButton>
        </span>
      </div>
      <ContactForm
        ref="formRef"
        submit-label="Create"
        :loading="loading"
        :server-error="serverError"
        @submit="handleCreate"
        @cancel="router.back()"
      />
    </AppCard>

    <!-- FR-023: unsaved changes ask before route leave. -->
    <!-- v-if: the dialog mounts per question and unmounts with the answer, so
         no exit animation of a previous dialog can answer the next one. -->
    <ConfirmDialog
      v-if="guard.showLeaveConfirm.value"
      :show="true"
      title="Leave without saving?"
      message="Your new contact will be kept as a draft on this device, and offered the next time you create one."
      confirm-text="Leave"
      @confirm="guard.answerLeave(true)"
      @cancel="guard.answerLeave(false)"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useContactsStore } from '@/stores/contacts'
import { getApiError } from '@/api/client'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import ContactForm from '@/components/contacts/ContactForm.vue'
import { clearContactDraft, loadContactDraft, type ContactDraft } from '@/components/contacts/contact-draft'
import { useFormGuard } from '@/components/contacts/use-form-guard'
import { emptyForm } from '@/utils/contact-form'
import { formatAgo } from '@/utils/format'

const router = useRouter()
const store = useContactsStore()
const formRef = ref<InstanceType<typeof ContactForm>>()
const loading = ref(false)
const serverError = ref('')
const draft = ref<ContactDraft | null>(null)

// The create form's draft is keyed 'new' — there is no contact id yet.
const DRAFT_KEY = 'new'

onMounted(() => {
  draft.value = loadContactDraft(DRAFT_KEY)
})

const guard = useFormGuard({
  isDirty: () => formRef.value?.isDirty() ?? false,
  isSaving: () => loading.value,
  draftKey: DRAFT_KEY,
  getFormData: () => formRef.value?.form ?? emptyForm(),
})

function restoreDraft() {
  if (!draft.value) return
  formRef.value?.applyFormData(draft.value.form)
  draft.value = null
}

function discardDraft() {
  clearContactDraft(DRAFT_KEY)
  draft.value = null
}

function formatDraftTime(savedAt: number): string {
  return formatAgo(new Date(savedAt).toISOString())
}

async function handleCreate() {
  if (!formRef.value) return
  loading.value = true
  serverError.value = ''
  try {
    await store.createContact(formRef.value.getFieldsPayload())
    // Created: the navigation to the list must not trip the unsaved-changes
    // guard — the guard runs after the finally cleared `saving`.
    formRef.value?.markPristine()
    clearContactDraft(DRAFT_KEY)
    router.push({ name: 'contacts' })
  } catch (err: unknown) {
    // FR-022: one alert at the top of the form, every input kept, focus moved
    // there by the form. A refused create must not silently route nowhere.
    serverError.value = getApiError(err, 'Failed to create contact')
  } finally {
    loading.value = false
  }
}
</script>
