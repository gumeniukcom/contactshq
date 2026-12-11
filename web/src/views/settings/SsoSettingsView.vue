<template>
  <div class="max-w-2xl">
    <PageHeader
      title="Single Sign-On"
      description="Sign in with your identity provider instead of a password."
    />

    <!-- URL params feedback (the server 307s here from the link callback) -->
    <div
      v-if="linkedParam"
      class="mb-4 p-3 rounded-md bg-green-50 dark:bg-green-500/20 text-green-800 dark:text-green-300 text-sm"
      role="status"
    >
      Your account is now linked — you can sign in with the provider.
    </div>
    <div
      v-else-if="errorParam"
      class="mb-4 p-3 rounded-md bg-red-50 dark:bg-red-500/20 text-red-800 dark:text-red-300 text-sm"
      role="alert"
    >
      {{ linkErrorMessage }}
    </div>

    <!-- Feature off: say so, offer nothing (spec 011, FR-030) -->
    <AppCard v-if="!configured">
      <p class="text-sm text-muted-foreground">
        Single sign-on is not configured on this instance. The administrator can enable it with an OpenID
        Connect provider (see the configuration documentation).
      </p>
    </AppCard>

    <template v-else>
      <!-- Linked identities -->
      <AppCard v-if="identities.length > 0" class="mb-4">
        <h2 class="text-lg font-semibold text-foreground mb-4">Linked sign-ins</h2>
        <ul class="divide-y">
          <li
            v-for="identity in identities"
            :key="identity.id"
            class="py-3 flex items-center justify-between gap-4"
          >
            <div class="min-w-0">
              <p class="font-medium text-foreground truncate">{{ identity.display_name }}</p>
              <p class="text-sm text-muted-foreground truncate">
                {{ identity.issuer }} · linked {{ formatDateTime(identity.created_at) }}
              </p>
            </div>
            <div class="flex items-center gap-3">
              <AppButton
                variant="danger"
                size="sm"
                :disabled="unlinkDisabled()"
                @click="pendingUnlink = identity"
              >
                Unlink
              </AppButton>
            </div>
          </li>
        </ul>
        <p v-if="lastIdentityHint" class="mt-3 text-sm text-muted-foreground">
          {{ lastIdentityHint }}
        </p>
      </AppCard>

      <AppCard v-else>
        <h2 class="text-lg font-semibold text-foreground mb-2">No linked sign-ins</h2>
        <p class="text-sm text-muted-foreground mb-4">
          Link your account to sign in with the provider. You will still be able to sign in with your
          password.
        </p>
      </AppCard>

      <!-- Connect -->
      <AppCard class="mt-4">
        <div class="flex items-center justify-between gap-4">
          <div>
            <p class="font-medium text-foreground">Connect {{ providerName }}</p>
            <p class="text-sm text-muted-foreground">
              You will be sent to the provider to confirm, and returned here.
            </p>
          </div>
          <AppButton :loading="linking" @click="handleConnect"> Connect </AppButton>
        </div>
      </AppCard>
    </template>

    <ConfirmDialog
      :show="pendingUnlink !== null"
      title="Unlink sign-in"
      :message="unlinkConfirmMessage"
      confirm-text="Unlink"
      :loading="unlinking"
      @confirm="confirmUnlink"
      @cancel="pendingUnlink = null"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import {
  getAuthConfig,
  listOidcIdentities,
  oidcErrorMessage,
  startOidcLink,
  unlinkOidcIdentity,
  type OidcIdentity,
} from '@/api/oidc'
import { useAuthStore } from '@/stores/auth'
import { formatDateTime } from '@/utils/date'
import AppCard from '@/components/ui/AppCard.vue'
import AppButton from '@/components/ui/AppButton.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'

const route = useRoute()
const auth = useAuthStore()

const configured = ref(false)
const providerName = ref('the provider')
const identities = ref<OidcIdentity[]>([])
const linking = ref(false)
const unlinking = ref(false)
const pendingUnlink = ref<OidcIdentity | null>(null)

const linkedParam = route.query.linked === 'true'
const errorParam = typeof route.query.error === 'string' ? route.query.error : ''
const linkErrorMessage = oidcErrorMessage(errorParam || null)

// The pre-warning (spec 011, FR-030): the page knows has_password, so the last-method
// guard is an explanation beside the button, not a surprise 409 after the click.
const hasPassword = computed(() => auth.user?.has_password ?? false)
const lastIdentityHint = computed(() => {
  if (hasPassword.value || identities.value.length !== 1) return ''
  return 'Set a password in Settings → Password before unlinking your only sign-in method.'
})

function unlinkDisabled(): boolean {
  return !hasPassword.value && identities.value.length === 1
}

const unlinkConfirmMessage = computed(() => {
  if (pendingUnlink.value && !hasPassword.value) {
    return 'This is your only sign-in method — set a password first if you want to remove it. Unlink anyway is not available.'
  }
  return `Unlink ${pendingUnlink.value?.display_name ?? 'this sign-in'}? You will no longer be able to sign in with it.`
})

onMounted(async () => {
  try {
    const { data } = await getAuthConfig()
    if (data.oidc) {
      configured.value = true
      providerName.value = data.oidc.display_name
    }
  } catch {
    configured.value = false
  }
  await loadIdentities()
})

async function loadIdentities() {
  try {
    const { data } = await listOidcIdentities()
    identities.value = data.identities ?? []
  } catch {
    identities.value = []
  }
}

async function handleConnect() {
  linking.value = true
  try {
    const { data } = await startOidcLink()
    // Top-level navigation, like the sign-in button: the callback must land in this tab.
    window.location.assign(data.auth_url)
  } finally {
    linking.value = false
  }
}

async function confirmUnlink() {
  if (!pendingUnlink.value) return
  unlinking.value = true
  try {
    await unlinkOidcIdentity(pendingUnlink.value.id)
    pendingUnlink.value = null
    await loadIdentities()
  } catch {
    // The 409 arrives only for the race the pre-warning could not see; the message
    // from the server names the remedy.
  } finally {
    unlinking.value = false
  }
}
</script>
