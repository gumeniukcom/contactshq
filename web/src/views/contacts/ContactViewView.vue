<template>
  <div class="max-w-5xl">
    <div v-if="loading" class="py-12 text-center text-sm text-muted-foreground">Loading…</div>

    <template v-else-if="contact">
      <!-- Back and the two actions the diagram pins: Edit, plus an overflow menu
           carrying vCard, QR and Delete — delete is not a filled button on the
           page (FR-023b: destructive actions are separated). -->
      <div class="flex items-center justify-between mb-4">
        <RouterLink
          :to="{ name: 'contacts' }"
          class="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
          <ChevronLeftIcon class="size-4" />
          Contacts
        </RouterLink>
        <div class="flex items-center gap-2">
          <AppButton size="sm" @click="router.push({ name: 'contact-edit', params: { id } })">
            Edit
          </AppButton>
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <AppButton size="sm" variant="outline" aria-label="More actions">
                <CaretDownIcon class="size-4" />
              </AppButton>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-44">
              <DropdownMenuItem @click="downloadVCard">
                <DownloadIcon class="size-4" /> Download vCard
              </DropdownMenuItem>
              <DropdownMenuItem @click="showQR = true">
                <GridIcon class="size-4" /> QR code
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" @click="showDeleteConfirm = true">
                <TrashIcon class="size-4" /> Delete
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      <!-- Hero: name, primary email and phone, organisation, categories above the
           fold (story 3). -->
      <AppCard class="mb-6">
        <div class="flex flex-col sm:flex-row items-start gap-6">
          <ContactAvatar
            :first-name="contact.first_name"
            :last-name="contact.last_name"
            :photo-uri="contact.photo_uri"
            size="xl"
          />
          <div class="min-w-0 flex-1">
            <h1 class="text-2xl font-bold text-foreground truncate">{{ displayName }}</h1>
            <p v-if="subtitle" class="text-sm text-muted-foreground mt-1">{{ subtitle }}</p>
            <div class="mt-3 flex flex-col sm:flex-row gap-x-8 gap-y-1">
              <a
                v-if="primaryEmail"
                :href="`mailto:${primaryEmail}`"
                class="text-sm text-brand hover:underline truncate"
                >{{ primaryEmail }}</a
              >
              <a
                v-if="primaryPhone"
                :href="`tel:${primaryPhone}`"
                class="text-sm text-brand hover:underline truncate"
                >{{ primaryPhone
                }}<span v-if="primaryPhoneType" class="text-muted-foreground">
                  ({{ primaryPhoneType }})</span
                ></a
              >
            </div>
            <div v-if="categories.length" class="mt-3 flex flex-wrap gap-1">
              <span
                v-for="c in categories"
                :key="c"
                class="inline-flex items-center rounded-full bg-muted px-2 py-0.5 text-xs text-foreground"
              >
                {{ c }}
              </span>
            </div>
          </div>
        </div>
      </AppCard>

      <!-- Two columns below 1024px stack (the diagram's Details and About). Only
           sections that hold something are rendered: an empty "No addresses" block
           is noise on the screen people reach for to look up a phone number. -->
      <div class="grid grid-cols-1 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)] gap-6">
        <div class="space-y-4">
          <AppCard v-if="emails.length || phones.length">
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
              Emails & Phones
            </h2>
            <dl class="space-y-2">
              <CopyableRow
                v-for="e in emails"
                :key="e.id"
                :label="e.type || 'email'"
                :value="e.value"
                :href="`mailto:${e.value}`"
              />
              <CopyableRow
                v-for="p in phones"
                :key="p.id"
                :label="p.type || 'phone'"
                :value="p.value"
                :href="`tel:${p.value}`"
              />
            </dl>
          </AppCard>

          <AppCard v-if="addresses.length">
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
              Addresses
            </h2>
            <dl class="space-y-2">
              <CopyableRow
                v-for="a in addresses"
                :key="a.id"
                :label="a.type || 'address'"
                :value="formatAddress(a)"
              />
            </dl>
          </AppCard>

          <AppCard v-if="urls.length || ims.length">
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
              Web & Messaging
            </h2>
            <dl class="space-y-2">
              <CopyableRow
                v-for="u in urls"
                :key="u.id"
                :label="u.type || 'url'"
                :value="u.value"
                :href="u.value"
              />
              <CopyableRow v-for="im in ims" :key="im.id" :label="im.type || 'im'" :value="im.value" />
            </dl>
          </AppCard>

          <AppCard
            v-if="
              hasOrganization ||
              contact.note ||
              contact.bday ||
              contact.anniversary ||
              contact.nickname ||
              contact.geo ||
              contact.tz ||
              contact.gender
            "
          >
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
              Organization · Dates · Note
            </h2>
            <dl class="space-y-2">
              <CopyableRow v-if="contact.org" label="Company" :value="contact.org" />
              <CopyableRow v-if="contact.department" label="Department" :value="contact.department" />
              <CopyableRow v-if="contact.title" label="Title" :value="contact.title" />
              <CopyableRow v-if="contact.role" label="Role" :value="contact.role" />
              <CopyableRow v-if="contact.nickname" label="Nickname" :value="contact.nickname" />
              <CopyableRow v-if="contact.bday" label="Birthday" :value="contact.bday" />
              <CopyableRow v-if="contact.anniversary" label="Anniversary" :value="contact.anniversary" />
              <CopyableRow v-if="contact.gender" label="Gender" :value="contact.gender" />
              <CopyableRow v-if="contact.tz" label="Time zone" :value="contact.tz" />
              <CopyableRow v-if="contact.geo" label="Location" :value="contact.geo" />
              <CopyableRow v-if="contact.note" label="Note" :value="contact.note" />
            </dl>
          </AppCard>
        </div>

        <!-- About: every figure the API carries that is not a property. -->
        <div>
          <AppCard>
            <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">About</h2>
            <dl class="space-y-2">
              <CopyableRow label="Updated" :value="formatDateTime(contact.updated_at)" />
              <CopyableRow label="Created" :value="formatDateTime(contact.created_at)" />
              <CopyableRow label="Change sequence" :value="contact.etag" />
            </dl>
          </AppCard>
        </div>
      </div>

      <AppModal :show="showQR" label="Contact QR code" @close="showQR = false">
        <h3 class="text-lg font-medium text-foreground mb-4">{{ displayName }}</h3>
        <img v-if="qrUrl" :src="qrUrl" :alt="`QR code for ${displayName}`" class="mx-auto" />
        <p v-else class="text-center text-sm text-muted-foreground py-8">Loading QR code…</p>
      </AppModal>

      <ConfirmDialog
        :show="showDeleteConfirm"
        title="Delete Contact"
        :message="`Delete ${displayName}? This cannot be undone.`"
        confirm-text="Delete"
        :loading="deleting"
        @confirm="handleDelete"
        @cancel="showDeleteConfirm = false"
      />
    </template>

    <div v-else-if="notFound" class="py-12 text-center text-sm text-muted-foreground">Contact not found.</div>
    <div v-else-if="loadError" class="py-12 text-center">
      <p class="text-sm text-red-600 dark:text-red-400 mb-4">{{ loadError }}</p>
      <AppButton :loading="loading" @click="loadContact">Retry</AppButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { CaretDownIcon, ChevronLeftIcon, DownloadIcon, GridIcon, TrashIcon } from '@radix-icons/vue'
import type { Contact, ContactAddress } from '@/types'
import { getContact, getVCard, getQRCode } from '@/api/contacts'
import { useContactsStore } from '@/stores/contacts'
import { useToast } from '@/composables/useToast'
import { getApiError, isNotFoundResponse } from '@/api/client'
import AppCard from '@/components/ui/AppCard.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppModal from '@/components/ui/AppModal.vue'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import ContactAvatar from '@/components/contacts/ContactAvatar.vue'
import CopyableRow from '@/components/contacts/CopyableRow.vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { formatDateTime } from '@/utils/date'

const route = useRoute()
const router = useRouter()
const store = useContactsStore()
const toast = useToast()

const id = route.params.id as string
const contact = ref<Contact | null>(null)
const loadError = ref('')
const notFound = ref(false)
const loading = ref(true)
const deleting = ref(false)
const showQR = ref(false)
const showDeleteConfirm = ref(false)
const qrUrl = ref('')

const emails = computed(() => contact.value?.emails ?? [])
const phones = computed(() => contact.value?.phones ?? [])
const addresses = computed(() => contact.value?.addresses ?? [])
const urls = computed(() => contact.value?.urls ?? [])
const ims = computed(() => contact.value?.ims ?? [])
const categories = computed(() => (contact.value?.categories ?? []).map((c) => c.value))

const primaryEmail = computed(() => {
  const c = contact.value
  if (!c) return ''
  if (c.emails?.length) return (c.emails.find((e) => e.pref === 1) ?? c.emails[0]).value
  return c.email
})

const primaryPhone = computed(() => {
  const c = contact.value
  if (!c) return ''
  if (c.phones?.length) return (c.phones.find((p) => p.pref === 1) ?? c.phones[0]).value
  return c.phone
})

const primaryPhoneType = computed(() => {
  const c = contact.value
  if (!c?.phones?.length) return ''
  return (c.phones.find((p) => p.pref === 1) ?? c.phones[0]).type || ''
})

const hasOrganization = computed(() => {
  const c = contact.value
  if (!c) return false
  return !!(c.org || c.department || c.title || c.role)
})

const displayName = computed(() => {
  const c = contact.value
  if (!c) return ''
  return [c.name_prefix, c.first_name, c.last_name].filter(Boolean).join(' ') || c.email || 'Unnamed contact'
})

const subtitle = computed(() => {
  const c = contact.value
  if (!c) return ''
  return [c.title, c.org].filter(Boolean).join(' · ')
})

function formatAddress(a: ContactAddress): string {
  return [a.street, a.city, a.region, a.postal_code, a.country].filter(Boolean).join(', ')
}

onMounted(loadContact)

async function loadContact() {
  loading.value = true
  loadError.value = ''
  notFound.value = false
  try {
    const { data } = await getContact(id)
    contact.value = data
  } catch (err: unknown) {
    // A 404 is "not found"; anything else is an error with a retry — the two must not
    // wear the same text, or a 500 tells the owner their contact is gone.
    if (isNotFoundResponse(err)) {
      notFound.value = true
    } else {
      loadError.value = getApiError(err, 'Failed to load contact')
    }
  } finally {
    loading.value = false
  }
}

// The QR code is generated server-side; fetch it only when the user asks to see it.
watch(showQR, async (open) => {
  if (!open || qrUrl.value) return
  try {
    const { data } = await getQRCode(id)
    qrUrl.value = URL.createObjectURL(new Blob([data], { type: 'image/png' }))
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to load QR code'))
  }
})

onUnmounted(() => {
  if (qrUrl.value) URL.revokeObjectURL(qrUrl.value)
})

async function downloadVCard() {
  try {
    const { data } = await getVCard(id)
    const url = URL.createObjectURL(new Blob([data], { type: 'text/vcard' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `${contact.value?.first_name || 'contact'}.vcf`
    a.click()
    URL.revokeObjectURL(url)
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to download vCard'))
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await store.deleteContact(id)
    toast.success('Contact deleted')
    router.push({ name: 'contacts' })
  } catch (err: unknown) {
    // The contact is still on the server; the row is still right.
    toast.error(getApiError(err, 'Failed to delete contact'))
    showDeleteConfirm.value = false
  } finally {
    deleting.value = false
  }
}
</script>
