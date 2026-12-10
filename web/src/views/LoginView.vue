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
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { getApiError } from '@/api/client'
import AppInput from '@/components/ui/AppInput.vue'
import AppButton from '@/components/ui/AppButton.vue'

const router = useRouter()
const auth = useAuthStore()

const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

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
