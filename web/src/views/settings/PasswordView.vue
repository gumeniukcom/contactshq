<template>
  <div class="max-w-lg">
    <PageHeader :title="hasPassword ? 'Change Password' : 'Set a Password'" />

    <AppCard>
      <!--
        A provisioned account has no password (spec 011, FR-024): this is the "set a
        password" form — no current-password field, because there is nothing to confirm.
        The same page becomes the ordinary change form once a password exists.
      -->
      <p v-if="!hasPassword" class="mb-4 text-sm text-muted-foreground">
        Your account was created through single sign-on and has no password. Setting one
        lets you sign in directly — and unlink your provider sign-in if you ever want to.
      </p>

      <form class="space-y-4" @submit.prevent="handleChange">
        <AppInput
          v-if="hasPassword"
          v-model="form.old_password"
          label="Current Password"
          type="password"
          id="old_password"
          autocomplete="current-password"
        />
        <AppInput
          v-model="form.new_password"
          :label="hasPassword ? 'New Password' : 'Password'"
          type="password"
          id="new_password"
          autocomplete="new-password"
        />
        <AppInput
          v-model="confirmPassword"
          label="Confirm New Password"
          type="password"
          id="confirm_password"
          :error="confirmError"
        />

        <div class="flex justify-end gap-3 pt-4">
          <AppButton type="submit" :loading="loading">
            {{ hasPassword ? 'Change Password' : 'Set Password' }}
          </AppButton>
        </div>

        <p v-if="success" class="text-sm text-green-600 dark:text-green-400">
          {{ hasPassword ? 'Password changed successfully.' : 'Password set successfully.' }}
        </p>
        <p v-if="error" class="text-sm text-destructive">{{ error }}</p>
      </form>
    </AppCard>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { changePassword } from '@/api/users'
import { useAuthStore } from '@/stores/auth'
import AppCard from '@/components/ui/AppCard.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppButton from '@/components/ui/AppButton.vue'

const auth = useAuthStore()

// Set vs change, from the server's own word (spec 011, FR-063 of spec 001): an account
// provisioned through SSO has no password, so there is no current one to ask for.
const hasPassword = computed(() => auth.user?.has_password ?? true)

const loading = ref(false)
const success = ref(false)
const error = ref('')
const confirmPassword = ref('')

const form = reactive({
  old_password: '',
  new_password: '',
})

const confirmError = computed(() =>
  confirmPassword.value && confirmPassword.value !== form.new_password ? 'Passwords do not match' : '',
)

async function handleChange() {
  if (form.new_password !== confirmPassword.value) return
  loading.value = true
  success.value = false
  error.value = ''
  try {
    await changePassword(form)
    success.value = true
    form.old_password = ''
    form.new_password = ''
    confirmPassword.value = ''
  } catch (e: unknown) {
    error.value =
      (e as { response?: { data?: { error?: string } } })?.response?.data?.error ||
      'Failed to change password'
  } finally {
    loading.value = false
  }
}
</script>
