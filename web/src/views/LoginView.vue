<template>
  <!--
    The sign-in diagram (spec 010): a 360px card centred on the background, no
    other chrome, 16px margins on mobile, and the server's message as one alert
    with role=alert below the button — not a field error, because the server
    refuses the pair, not the email. The card stays generic enough for the
    backlog's bootstrap sign-up form.
  -->
  <div class="min-h-screen flex items-center justify-center bg-background px-4">
    <div class="w-full max-w-[360px]">
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-foreground">ContactsHQ</h1>
        <p class="mt-2 text-sm text-muted-foreground">Sign in to your instance</p>
      </div>

      <div class="bg-card rounded-lg border border-border p-6">
        <form class="space-y-4" @submit.prevent="handleLogin">
          <AppInput
            v-model="email"
            label="Email"
            type="email"
            placeholder="you@example.com"
            id="email"
            autocomplete="email"
          />
          <AppInput
            v-model="password"
            label="Password"
            type="password"
            placeholder="Password"
            id="password"
            autocomplete="current-password"
          />
          <AppButton type="submit" class="w-full" :loading="loading"> Sign In </AppButton>
        </form>

        <!--
          Single sign-on (spec 011, FR-028): one button per configured provider (one in
          this release), rendered only when /auth/config carries the oidc block. The
          click navigates the TOP-LEVEL window to the provider — a fetch-and-popup would
          land the callback in a tab that never started the flow.
        -->
        <template v-if="oidcConfig">
          <div class="relative my-4" aria-hidden="true">
            <div class="absolute inset-0 flex items-center"><span class="w-full border-t" /></div>
            <div class="relative flex justify-center text-xs uppercase">
              <span class="bg-card px-2 text-muted-foreground">or</span>
            </div>
          </div>
          <AppButton
            variant="outline"
            class="w-full"
            :loading="oidcLoading"
            @click="handleOidcLogin"
          >
            Sign in with {{ oidcConfig.display_name }}
          </AppButton>
        </template>

        <p
          v-if="error"
          role="alert"
          class="mt-4 rounded-lg border border-destructive/50 bg-destructive/10 px-3 py-2 text-sm text-foreground"
        >
          {{ error }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { getApiError } from '@/api/client'
import { getAuthConfig, startOidcLogin } from '@/api/oidc'
import AppInput from '@/components/ui/AppInput.vue'
import AppButton from '@/components/ui/AppButton.vue'

const router = useRouter()
const auth = useAuthStore()

const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

const oidcConfig = ref<{ display_name: string; allow_provisioning: boolean } | null>(null)
const oidcLoading = ref(false)

onMounted(async () => {
  // The button appears only when the server says the feature is armed; a failed fetch
  // leaves it hidden — a login page must never block on a status call.
  try {
    const { data } = await getAuthConfig()
    oidcConfig.value = data.oidc ?? null
  } catch {
    oidcConfig.value = null
  }
})

async function handleOidcLogin() {
  error.value = ''
  oidcLoading.value = true
  try {
    const { data } = await startOidcLogin()
    window.location.assign(data.auth_url)
  } catch (e: unknown) {
    oidcLoading.value = false
    error.value = getApiError(e, 'Failed to start single sign-on')
  }
}

async function handleLogin() {
  error.value = ''
  loading.value = true
  try {
    await auth.login({ email: email.value, password: password.value })
    router.push({ name: 'dashboard' })
  } catch (e: unknown) {
    // getApiError prefers the server's message — a wrong password, a locked-out
    // limiter, or a profile-load failure each says what actually happened.
    error.value = getApiError(e, 'Invalid email or password')
  } finally {
    loading.value = false
  }
}
</script>
