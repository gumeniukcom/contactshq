<template>
  <!--
    The public sign-in callback (spec 011, FR-029): the server redirected here with a
    one-time code after the provider round trip. This page exchanges the code, shows
    progress while doing so, and on any error shows the specific message with a way
    back to sign-in. The code is stripped from the URL before anything else — a reload
    must not resend a dead code — and is never persisted.
  -->
  <div class="min-h-screen flex items-center justify-center bg-background px-4">
    <div class="w-full max-w-[360px]">
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-foreground">ContactsHQ</h1>
        <p class="mt-2 text-sm text-muted-foreground">Completing sign-in…</p>
      </div>

      <div class="bg-card rounded-lg border border-border p-6">
        <div v-if="!error" class="flex items-center justify-center gap-3 py-4" role="status">
          <svg class="size-5 animate-spin text-muted-foreground" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
          </svg>
          <p class="text-sm text-muted-foreground">Signing you in…</p>
        </div>

        <template v-else>
          <p role="alert" class="text-sm text-foreground">{{ error }}</p>
          <div class="mt-4">
            <RouterLink to="/login">
              <AppButton variant="outline" class="w-full">Back to sign in</AppButton>
            </RouterLink>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { oidcErrorMessage } from '@/api/oidc'
import { getApiError } from '@/api/client'
import AppButton from '@/components/ui/AppButton.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const error = ref('')

onMounted(async () => {
  const code = typeof route.query.code === 'string' ? route.query.code : ''

  // Strip the query first: the code is single-use and short-lived, and a reload of
  // this URL must not resend a dead code (spec 011, FR-029). history.replaceState
  // keeps the router out of it — the location changes, nothing navigates.
  router.replace({ query: {} })

  if (typeof route.query.error === 'string') {
    error.value = oidcErrorMessage(route.query.error)
    return
  }

  if (!code) {
    error.value = oidcErrorMessage(null)
    return
  }

  try {
    await auth.exchangeOidcCode(code)
    router.push({ name: 'dashboard' })
  } catch (e: unknown) {
    // A 401 here is the exchange's own refusal (expired, used, or the browser binding
    // missing) — the server's message says which. Anything else is a hiccup.
    error.value = getApiError(e, oidcErrorMessage('code_invalid'))
  }
})
</script>
