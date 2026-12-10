<template>
  <div class="space-y-2">
    <label v-if="label" class="block text-sm font-medium text-foreground">{{ label }}</label>

    <div v-if="modelValue.length === 0" class="text-sm text-muted-foreground italic">
      No {{ addLabel || label?.toLowerCase() }}
    </div>

    <div v-for="(item, i) in modelValue" :key="i" class="flex items-start gap-2">
      <!-- Type selector -->
      <select
        v-if="typeOptions && typeOptions.length"
        :value="item.type"
        :aria-label="`${label} type`"
        class="w-28 flex-shrink-0 rounded-md border border-input bg-background text-foreground focus:border-ring focus:ring-ring sm:text-sm px-2 py-2 mt-1"
        @change="updateType(i, ($event.target as HTMLSelectElement).value)"
      >
        <option value="">—</option>
        <option v-for="opt in typeOptions" :key="opt" :value="opt">
          {{ opt.charAt(0).toUpperCase() + opt.slice(1) }}
        </option>
      </select>

      <!-- Value input. Errors are checked on blur (FR-022) and shown below the
           field with aria-invalid and aria-describedby. -->
      <div class="flex-1">
        <Input
          :id="`${rowId(i)}`"
          :type="inputType || 'text'"
          :model-value="item.value"
          :placeholder="placeholder"
          :aria-invalid="rowError(i) ? 'true' : undefined"
          :aria-describedby="rowError(i) ? `${rowId(i)}-error` : undefined"
          :class="cn('flex-1', rowError(i) && 'border-destructive')"
          @update:model-value="(v: string | number) => updateValue(i, String(v))"
          @blur="$emit('rowBlur', i)"
        />
        <p v-if="rowError(i)" :id="`${rowId(i)}-error`" class="mt-1 text-sm text-destructive" role="alert">
          {{ rowError(i) }}
        </p>
      </div>

      <!-- Remove button -->
      <button
        type="button"
        class="flex-shrink-0 text-muted-foreground hover:text-foreground transition-colors p-1 mt-1"
        :aria-label="`Remove ${label?.toLowerCase()}`"
        @click="remove(i)"
      >
        <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
        </svg>
      </button>
    </div>

    <button type="button" class="text-sm text-brand hover:text-brand/80 font-medium" @click="add">
      + Add {{ addLabel || label?.toLowerCase() }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { useId } from 'vue'
import type { ContactFormField } from '@/types'
import { Input } from '@/components/ui/input'
import { cn } from 'cn'

const props = defineProps<{
  modelValue: ContactFormField[]
  label?: string
  placeholder?: string
  inputType?: string
  typeOptions?: string[]
  addLabel?: string
  /** Per-row validation messages, keyed by row index (FR-022). */
  errors?: Record<number, string>
  /** Stable id prefix for the row inputs, so a failed submit can focus them. */
  idPrefix?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: ContactFormField[]]
  /** A row's value input lost focus — the moment blur rules are checked. */
  rowBlur: [index: number]
}>()

function rowError(i: number): string | undefined {
  return props.errors?.[i]
}

const uid = useId()
function rowId(i: number): string {
  return `${props.idPrefix ?? uid}-row-${i}`
}

function updateValue(i: number, value: string) {
  const arr = [...props.modelValue]
  arr[i] = { ...arr[i], value }
  emit('update:modelValue', arr)
}

function updateType(i: number, type: string) {
  const arr = [...props.modelValue]
  arr[i] = { ...arr[i], type }
  emit('update:modelValue', arr)
}

function remove(i: number) {
  const arr = [...props.modelValue]
  arr.splice(i, 1)
  emit('update:modelValue', arr)
}

function add() {
  const defaultType = props.typeOptions?.[0] ?? ''
  emit('update:modelValue', [...props.modelValue, { value: '', type: defaultType }])
}
</script>
