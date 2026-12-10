<template>
  <!-- AppInput adapter (spec 010 FR-004): label + primitive Input + error under the field
       + the password show/hide the forms already use. The primitive's aria-invalid and
       aria-describedby wiring comes with it. -->
  <div>
    <Label v-if="label" :for="inputId" class="block text-sm font-medium text-foreground mb-1">
      {{ label }}
    </Label>
    <div class="relative">
      <Input
        :id="inputId"
        :type="inputType"
        :model-value="modelValue"
        :placeholder="placeholder"
        :disabled="disabled"
        :autocomplete="autocomplete"
        :aria-invalid="!!error"
        :aria-describedby="error ? errorId : undefined"
        :class="cn(error && 'border-destructive', type === 'password' && 'pr-9')"
        @update:model-value="$emit('update:modelValue', String($event))"
      />
      <button
        v-if="type === 'password'"
        type="button"
        class="absolute inset-y-0 right-0 flex items-center pr-2 text-muted-foreground hover:text-foreground"
        :aria-label="visible ? 'Hide password' : 'Show password'"
        @click="visible = !visible"
      >
        <svg v-if="visible" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 4.411m0 0L21 21"
          />
        </svg>
        <svg v-else class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
          />
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"
          />
        </svg>
      </button>
    </div>
    <p v-if="error" :id="errorId" class="mt-1 text-sm text-destructive" role="alert">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, useId } from 'vue'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    modelValue?: string
    label?: string
    type?: string
    placeholder?: string
    disabled?: boolean
    error?: string
    id?: string
    /** Passed straight to the input. Login and password fields need real values so
     *  password managers can fill them; everything else opts out by default. */
    autocomplete?: string
  }>(),
  {
    modelValue: '',
    type: 'text',
    disabled: false,
    autocomplete: 'off',
  },
)

defineEmits<{
  'update:modelValue': [value: string]
}>()

const inputId = computed(() => props.id ?? `in-${useId()}`)
const errorId = computed(() => `${inputId.value}-error`)
const visible = ref(false)
const inputType = computed(() => {
  if (props.type === 'password') return visible.value ? 'text' : 'password'
  return props.type
})
</script>
