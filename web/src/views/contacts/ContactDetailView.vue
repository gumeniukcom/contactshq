<template>
  <div class="max-w-2xl">
    <div class="flex items-center justify-between mb-6">
      <PageHeader title="Edit Contact" />
    </div>

    <AppCard>
      <div v-if="loadingContact" class="py-8 text-center text-muted-foreground">Loading...</div>
      <!-- A failed load is an error with a retry, never a blank form: submitting a blank
           form wipes every managed property the form does not show (FR-023). -->
      <div v-else-if="loadError" class="py-12 text-center">
        <p class="text-sm text-red-600 dark:text-red-400 mb-4">{{ loadError }}</p>
        <AppButton :loading="loadingContact" @click="loadContact">Retry</AppButton>
      </div>
      <template v-else>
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
          :initial="contact"
          submit-label="Update"
          :loading="saving"
          :server-error="serverError"
          @submit="handleUpdate"
          @cancel="router.back()"
        />
      </template>
    </AppCard>

    <!-- FR-023: unsaved changes ask before route leave. -->
    <!-- v-if: the dialog mounts per question and unmounts with the answer, so
         no exit animation of a previous dialog can answer the next one. -->
    <ConfirmDialog
      v-if="guard.showLeaveConfirm.value"
      :show="true"
      title="Leave without saving?"
      message="Your changes will be kept as a draft on this device, and offered the next time you open this contact."
      confirm-text="Leave"
      @confirm="guard.answerLeave(true)"
      @cancel="guard.answerLeave(false)"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getContact } from '@/api/contacts'
import { useContactsStore } from '@/stores/contacts'
import type { Contact } from '@/types'
import AppCard from '@/components/ui/AppCard.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import AppButton from '@/components/ui/AppButton.vue'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import ContactForm from '@/components/contacts/ContactForm.vue'
import { clearContactDraft, loadContactDraft, type ContactDraft } from '@/components/contacts/contact-draft'
import { useFormGuard } from '@/components/contacts/use-form-guard'
import { useToast } from '@/composables/useToast'
import { getApiError } from '@/api/client'
import { emptyForm } from '@/utils/contact-form'
import { formatAgo } from '@/utils/format'

const toast = useToast()

const route = useRoute()
const router = useRouter()
const store = useContactsStore()

const contact = ref<Partial<Contact>>({})
const formRef = ref<InstanceType<typeof ContactForm>>()
const loadingContact = ref(true)
const loadError = ref('')
const saving = ref(false)
const serverError = ref('')
const draft = ref<ContactDraft | null>(null)
const id = route.params.id as string

const draftKey = computed(() => id)

async function loadContact() {
  loadingContact.value = true
  loadError.value = ''
  try {
    const { data } = await getContact(id)
    contact.value = data
    // Offer the draft only once the real form is in place, so restoring is a
    // diff against the server's copy, not a blank slate.
    draft.value = loadContactDraft(draftKey.value)
  } catch (err: unknown) {
    // Never fall through to the form: a blank form's Update wipes managed properties.
    loadError.value = getApiError(err, 'Failed to load contact')
  } finally {
    loadingContact.value = false
  }
}

onMounted(loadContact)

// FR-023: the guard, wired to the form's own dirty tracking.
const guard = useFormGuard({
  isDirty: () => formRef.value?.isDirty() ?? false,
  isSaving: () => saving.value,
  draftKey: draftKey.value,
  getFormData: () => formRef.value?.form ?? emptyForm(),
})

function restoreDraft() {
  if (!draft.value) return
  formRef.value?.applyFormData(draft.value.form)
  draft.value = null
}

function discardDraft() {
  clearContactDraft(draftKey.value)
  draft.value = null
}

function formatDraftTime(savedAt: number): string {
  return formatAgo(new Date(savedAt).toISOString())
}

async function handleUpdate() {
  if (!formRef.value) return
  saving.value = true
  serverError.value = ''
  try {
    await store.updateContact(id, formRef.value.getFieldsPayload())
    // Saved: nothing about this form is unsaved any more — the route-leave
    // guard reads this, and it runs in a microtask after the finally has
    // already cleared `saving`, so the flag alone cannot vouch for the save.
    formRef.value?.markPristine()
    clearContactDraft(draftKey.value)
    toast.success('Contact saved')
    router.push({ name: 'contact-detail', params: { id } })
  } catch (err: unknown) {
    // FR-022: one alert at the top of the form, every input kept, focus moved
    // there by the form itself. The toast channel is not doubled up.
    serverError.value = getApiError(err, 'Failed to save contact')
  } finally {
    saving.value = false
  }
}
</script>
