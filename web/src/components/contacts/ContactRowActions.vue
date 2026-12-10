<template>
  <!--
    ContactRowActions (spec 010 FR-019): the row's actions menu — view, edit,
    download vCard, QR code, delete — a separate tab stop from the name and the
    checkbox; the name is a real link and the row itself is not a tab stop.
    Delete sits at the bottom, separated, in the danger variant.
  -->
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <button
        class="inline-flex items-center justify-center size-8 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring"
        :aria-label="`Actions for ${name}`"
      >
        <DotsHorizontalIcon class="size-4" />
      </button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-44">
      <DropdownMenuItem @click="open('contact-detail')">
        <EyeOpenIcon class="size-4" /> View
      </DropdownMenuItem>
      <DropdownMenuItem @click="open('contact-edit')"> <Pencil1Icon class="size-4" /> Edit </DropdownMenuItem>
      <DropdownMenuItem @click="emit('vcard', contact)">
        <DownloadIcon class="size-4" /> Download vCard
      </DropdownMenuItem>
      <DropdownMenuItem @click="emit('qr', contact)"> <GridIcon class="size-4" /> QR code </DropdownMenuItem>
      <DropdownMenuSeparator />
      <DropdownMenuItem variant="destructive" @click="emit('delete', contact)">
        <TrashIcon class="size-4" /> Delete
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  DotsHorizontalIcon,
  DownloadIcon,
  EyeOpenIcon,
  GridIcon,
  Pencil1Icon,
  TrashIcon,
} from '@radix-icons/vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { Contact } from '@/types'

const props = defineProps<{ contact: Contact }>()

const emit = defineEmits<{
  vcard: [contact: Contact]
  qr: [contact: Contact]
  delete: [contact: Contact]
}>()

const router = useRouter()

const name = computed(() => {
  const c = props.contact
  return `${c.first_name ?? ''} ${c.last_name ?? ''}`.trim() || c.email || 'contact'
})

function open(routeName: 'contact-detail' | 'contact-edit') {
  void router.push({ name: routeName, params: { id: props.contact.id } })
}
</script>
