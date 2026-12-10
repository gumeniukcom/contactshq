import { onMounted, onUnmounted, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import type { ContactFormData } from '@/types'
import { clearContactDraft, saveContactDraft } from './contact-draft'

/**
 * The unsaved-changes guard (spec 010 FR-023): an edit form with unsaved
 * changes asks before route leave and before tab close. Leaving (either way)
 * writes the sessionStorage draft — the only thing that survives a session
 * expiry, because that is a full navigation whose guard runs with both tokens
 * already gone.
 *
 * The route-leave ask is a dialog the view renders; this composable parks the
 * navigation in a promise until the view calls answerLeave.
 */
export function useFormGuard(options: {
  isDirty: () => boolean
  draftKey: string
  getFormData: () => ContactFormData
  /** Set while a save is in flight — a navigating save has already asked. */
  isSaving?: () => boolean
}) {
  const showLeaveConfirm = ref(false)
  let resolveLeave: ((leave: boolean | undefined) => void) | null = null

  onBeforeRouteLeave(() => {
    // vue-router's valid guard answers are `undefined` (allow), `false` (stay)
    // and a redirect location — `true` is not one and fails the navigation
    // silently in production builds.
    if (!options.isDirty() || options.isSaving?.()) return undefined
    // The draft is written before the question: a tab closed after "Stay" still
    // keeps it, and a session that expires mid-dialog keeps it too.
    saveContactDraft(options.draftKey, options.getFormData())
    showLeaveConfirm.value = true
    return new Promise<boolean | undefined>((resolve) => {
      resolveLeave = resolve
    })
  })

  function answerLeave(leave: boolean) {
    showLeaveConfirm.value = false
    if (!leave) {
      // Staying: the draft written for the question is not wanted — the owner
      // still has the form open in front of them.
      clearContactDraft(options.draftKey)
    }
    resolveLeave?.(leave ? undefined : false)
    resolveLeave = null
  }

  function onBeforeUnload(event: BeforeUnloadEvent) {
    if (options.isDirty()) {
      saveContactDraft(options.draftKey, options.getFormData())
      // The browser's own "leave site?" — required by the spec's tab-close half.
      event.preventDefault()
      event.returnValue = ''
    }
  }

  onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
  onUnmounted(() => window.removeEventListener('beforeunload', onBeforeUnload))

  return { showLeaveConfirm, answerLeave }
}
