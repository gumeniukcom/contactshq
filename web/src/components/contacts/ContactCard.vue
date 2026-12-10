<template>
  <!--
    ContactCard (spec 010 FR-019, the cards view): the name is a real link into
    the contact and the actions menu is the row's own control — the card itself
    is not a tab stop, matching the table's behaviour.
  -->
  <div
    class="bg-card border rounded-lg p-4 hover:shadow-md transition-shadow"
    :class="selected ? 'ring-2 ring-ring border-brand' : 'border-border'"
  >
    <div class="flex items-start gap-3">
      <!-- Checkbox -->
      <input
        v-if="showCheckbox"
        type="checkbox"
        :checked="selected"
        class="mt-1 rounded border-input text-brand"
        :aria-label="`Select ${displayName}`"
        @change="$emit('toggleSelect', contact.id)"
      />

      <ContactAvatar
        :first-name="contact.first_name"
        :last-name="contact.last_name"
        :photo-uri="contact.photo_uri"
        size="lg"
      />
      <div class="min-w-0 flex-1">
        <h3 class="text-sm font-semibold text-foreground truncate">
          <RouterLink :to="{ name: 'contact-detail', params: { id: contact.id } }" class="hover:underline">
            <span v-if="contact.name_prefix" class="text-muted-foreground font-normal"
              >{{ contact.name_prefix }}
            </span>
            {{ displayName }}
          </RouterLink>
          <span v-if="contact.nickname" class="ml-1 text-muted-foreground text-xs font-normal"
            >"{{ contact.nickname }}"</span
          >
        </h3>
        <p v-if="contact.org" class="text-sm text-muted-foreground truncate">
          {{ contact.org }}
          <span v-if="contact.title" class="text-muted-foreground"> · {{ contact.title }}</span>
        </p>
        <p v-if="primaryEmail" class="text-sm text-muted-foreground truncate mt-1">{{ primaryEmail }}</p>
        <p v-if="primaryPhone" class="text-sm text-muted-foreground truncate">{{ primaryPhone }}</p>

        <!-- Category chips -->
        <div v-if="contact.categories?.length" class="flex flex-wrap gap-1 mt-2">
          <span
            v-for="cat in contact.categories.slice(0, 3)"
            :key="cat.id"
            class="inline-flex items-center px-2 py-0.5 rounded-full text-xs bg-muted text-foreground"
          >
            {{ cat.value }}
          </span>
          <span v-if="contact.categories.length > 3" class="text-xs text-muted-foreground">
            +{{ contact.categories.length - 3 }}
          </span>
        </div>
      </div>

      <!-- The same actions menu the table's rows carry (FR-019). -->
      <ContactRowActions
        :contact="contact"
        @vcard="$emit('vcard', $event)"
        @qr="$emit('qr', $event)"
        @delete="$emit('delete', $event)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { Contact } from '@/types'
import ContactAvatar from './ContactAvatar.vue'
import ContactRowActions from './ContactRowActions.vue'

const props = defineProps<{
  contact: Contact
  selected?: boolean
  showCheckbox?: boolean
}>()

defineEmits<{
  vcard: [contact: Contact]
  qr: [contact: Contact]
  delete: [contact: Contact]
  toggleSelect: [id: string]
}>()

const displayName = computed(() => {
  const first = props.contact.first_name || ''
  const last = props.contact.last_name || ''
  const name = `${first} ${last}`.trim()
  if (name) return name
  // Fallback: show primary email or org
  if (props.contact.email) return props.contact.email
  if (props.contact.emails?.length) return props.contact.emails[0].value
  if (props.contact.org) return props.contact.org
  return 'Unnamed'
})

const primaryEmail = computed(() => {
  if (props.contact.emails?.length) {
    const pref = props.contact.emails.find((e) => e.pref === 1) ?? props.contact.emails[0]
    return pref.value
  }
  return props.contact.email
})

const primaryPhone = computed(() => {
  if (props.contact.phones?.length) {
    const pref = props.contact.phones.find((p) => p.pref === 1) ?? props.contact.phones[0]
    return pref.value
  }
  return props.contact.phone
})
</script>
