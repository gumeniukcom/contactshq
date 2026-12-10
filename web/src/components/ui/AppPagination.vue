<template>
  <!--
    AppPagination adapter (spec 010 FR-004) on the Pagination primitive + the Select for
    the page size. The Showing-x-to-y-of-total line is ContactsHQ's own; the windowed
    page numbers come from Reka's pagination model.
  -->
  <div v-if="totalPages > 1 || showPerPage" class="flex items-center justify-between px-4 py-3">
    <div class="flex items-center gap-3">
      <span class="text-sm text-muted-foreground">
        Showing {{ (page - 1) * perPage + 1 }} to {{ Math.min(page * perPage, total) }} of {{ total }}
      </span>
      <Select v-if="showPerPage" :model-value="String(perPage)" @update:model-value="onPerPage">
        <SelectTrigger class="h-8 w-[110px] text-sm" aria-label="Rows per page">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="20">20 / page</SelectItem>
          <SelectItem value="50">50 / page</SelectItem>
          <SelectItem value="100">100 / page</SelectItem>
        </SelectContent>
      </Select>
    </div>
    <div v-if="totalPages > 1">
      <Pagination
        :page="page"
        :total="total"
        :items-per-page="perPage"
        :sibling-count="2"
        :show-edges="totalPages > 7"
        class="mx-0 w-auto"
        @update:page="$emit('update:page', $event)"
      >
        <PaginationContent v-slot="{ items }" class="flex items-center gap-1">
          <PaginationFirst />
          <PaginationPrevious />
          <template v-for="(item, index) in items" :key="index">
            <PaginationItem v-if="item.type === 'page'" :value="item.value" :is-active="item.value === page">
              {{ item.value }}
            </PaginationItem>
            <PaginationEllipsis v-else :index="index" />
          </template>
          <PaginationNext />
          <PaginationLast />
        </PaginationContent>
      </Pagination>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationFirst,
  PaginationItem,
  PaginationLast,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

const props = withDefaults(
  defineProps<{
    page: number
    perPage: number
    total: number
    showPerPage?: boolean
  }>(),
  {
    showPerPage: false,
  },
)

const emit = defineEmits<{
  'update:page': [value: number]
  'update:perPage': [value: number]
}>()

const totalPages = computed(() => Math.ceil(props.total / props.perPage))

function onPerPage(v: unknown) {
  const n = Number(v)
  if (!Number.isNaN(n) && n > 0) emit('update:perPage', n)
}
</script>
