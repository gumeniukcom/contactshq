<template>
  <div class="max-w-2xl">
    <h1 class="text-2xl font-bold text-foreground mb-6">Import Contacts</h1>

    <div class="flex gap-2 mb-6">
      <button
        v-for="t in tabs"
        :key="t"
        :class="[
          'px-4 py-2 text-sm font-medium rounded-md',
          tab === t
            ? 'bg-primary text-primary-foreground'
            : 'bg-secondary text-secondary-foreground border border-input hover:bg-secondary/80',
        ]"
        @click="tab = t"
      >
        {{ t }}
      </button>
    </div>

    <AppCard>
      <FileUpload :accept="tab === 'vCard' ? '.vcf' : '.csv'" @file="selectedFile = $event" />

      <div class="mt-4 flex justify-end">
        <AppButton :loading="loading" :disabled="!selectedFile" @click="handleImport"> Import </AppButton>
      </div>

      <div
        v-if="importError"
        class="mt-6 p-4 rounded-md bg-red-50 dark:bg-red-500/10 border border-red-200 dark:border-red-500/30"
      >
        <p class="text-sm text-red-700 dark:text-red-400">{{ importError }}</p>
      </div>

      <div
        v-if="result"
        class="mt-6 p-4 rounded-md border"
        :class="
          result.errors > 0
            ? 'bg-red-50 dark:bg-red-500/10 border-red-200 dark:border-red-500/30'
            : 'bg-muted/50 border-border'
        "
      >
        <p class="text-sm">
          <span class="font-medium text-green-700 dark:text-green-400">Imported: {{ result.imported }}</span>
          <span class="mx-2 text-border">|</span>
          <span class="text-muted-foreground">Skipped: {{ result.skipped }}</span>
          <template v-if="result.errors > 0">
            <span class="mx-2 text-border">|</span>
            <span class="font-medium text-red-700 dark:text-red-400">Failed: {{ result.errors }}</span>
          </template>
        </p>
        <p v-if="result.errors > 0" class="mt-2 text-sm text-red-700 dark:text-red-400">
          {{ result.errors }} contact(s) could not be imported. They were skipped — check the file and
          re-import the failed entries.
        </p>
      </div>
    </AppCard>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { importVCard, importCSV } from '@/api/import-export'
import type { ImportResult } from '@/types'
import { getApiError } from '@/api/client'
import AppCard from '@/components/ui/AppCard.vue'
import AppButton from '@/components/ui/AppButton.vue'
import FileUpload from '@/components/ui/FileUpload.vue'

const tabs = ['vCard', 'CSV'] as const
const tab = ref<(typeof tabs)[number]>('vCard')
const selectedFile = ref<File | null>(null)
const loading = ref(false)
const result = ref<ImportResult | null>(null)
const importError = ref('')

async function handleImport() {
  if (!selectedFile.value) return
  loading.value = true
  result.value = null
  importError.value = ''
  try {
    const fn = tab.value === 'vCard' ? importVCard : importCSV
    const { data } = await fn(selectedFile.value)
    result.value = data
  } catch (e: unknown) {
    // A transport failure is not an ImportResult: show it as the error it is, with
    // the server's reason, not as a zero-count "completed" run.
    importError.value = getApiError(e, 'Import failed')
  } finally {
    loading.value = false
  }
}
</script>
