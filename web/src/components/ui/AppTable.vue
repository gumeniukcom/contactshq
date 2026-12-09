<template>
  <!--
    AppTable adapter (spec 010 FR-004) on the Table primitive: same columns/rows/body-slot
    contract every screen already uses, with the primitive's row styling. Loading and
    empty states keep their cells so screens see no difference.
  -->
  <Table>
    <TableHeader>
      <TableRow class="hover:bg-transparent">
        <TableHead v-for="col in columns" :key="col.key" class="text-left">
          {{ col.label }}
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody>
      <TableRow v-if="loading" class="hover:bg-transparent">
        <TableCell :colspan="columns.length" class="py-8 text-center text-muted-foreground">
          Loading...
        </TableCell>
      </TableRow>
      <TableRow v-else-if="!rows.length" class="hover:bg-transparent">
        <TableCell :colspan="columns.length" class="py-8 text-center text-muted-foreground">
          {{ emptyText }}
        </TableCell>
      </TableRow>
      <slot v-else name="body" :rows="rows" />
    </TableBody>
  </Table>
</template>

<script setup lang="ts">
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'

withDefaults(
  defineProps<{
    columns: Array<{ key: string; label: string }>
    rows: unknown[]
    loading?: boolean
    emptyText?: string
  }>(),
  {
    loading: false,
    emptyText: 'No data found',
  },
)
</script>
