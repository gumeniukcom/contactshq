<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-foreground">Users</h1>
      <RouterLink to="/admin/users/new">
        <AppButton>Create User</AppButton>
      </RouterLink>
    </div>

    <AppCard>
      <div v-if="loadError" class="text-center py-8">
        <p class="text-sm text-red-600 dark:text-red-400 mb-3">{{ loadError }}</p>
        <AppButton size="sm" @click="load">Retry</AppButton>
      </div>
      <AppTable v-else :columns="columns" :rows="users" :loading="loading" empty-text="No users found">
        <template #body="{ rows }">
          <tr v-for="u in rows as User[]" :key="u.id" class="hover:bg-muted/50">
            <td class="px-4 py-4 text-sm font-medium text-foreground">{{ u.email }}</td>
            <td class="px-4 py-4 text-sm text-muted-foreground">{{ u.display_name }}</td>
            <td class="px-4 py-4 text-sm">
              <Select
                :model-value="u.role"
                @update:model-value="(role) => handleRoleChange(u.id, String(role))"
              >
                <SelectTrigger class="h-8 w-[90px] text-sm" aria-label="Filter by role">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="user">User</SelectItem>
                  <SelectItem value="admin">Admin</SelectItem>
                </SelectContent>
              </Select>
            </td>
            <td class="px-4 py-4 text-sm text-muted-foreground">{{ formatDate(u.created_at) }}</td>
            <td class="px-4 py-4 text-sm text-right">
              <button class="text-destructive hover:text-destructive/80" @click="confirmDelete(u)">
                Delete
              </button>
            </td>
          </tr>
        </template>
      </AppTable>
    </AppCard>

    <ConfirmDialog
      :show="!!deleteTarget"
      title="Delete User"
      :message="`Are you sure you want to delete ${deleteTarget?.email}?`"
      confirm-text="Delete"
      @confirm="handleDelete"
      @cancel="deleteTarget = null"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { listUsers, updateUserRole, deleteUser } from '@/api/admin'
import { getApiError } from '@/api/client'
import { useToast } from '@/composables/useToast'
import type { User } from '@/types'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppTable from '@/components/ui/AppTable.vue'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import { formatDate } from '@/utils/date'

const users = ref<User[]>([])
const loading = ref(true)
const deleteTarget = ref<User | null>(null)

const columns = [
  { key: 'email', label: 'Email' },
  { key: 'display_name', label: 'Name' },
  { key: 'role', label: 'Role' },
  { key: 'created_at', label: 'Created' },
  { key: 'actions', label: '' },
]

const toast = useToast()
const loadError = ref('')

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const { data } = await listUsers()
    users.value = data.users
  } catch (e: unknown) {
    loadError.value = getApiError(e, 'Failed to load users')
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function handleRoleChange(id: string, role: string) {
  try {
    await updateUserRole(id, { role })
  } catch (e: unknown) {
    // A refused role change left the select showing the role the server rejected —
    // demoting the last administrator answers 409, and the screen then claimed it
    // had happened. Reload to put the truth back, and say why.
    toast.error(getApiError(e, 'Failed to change role'))
    await load()
  }
}

function confirmDelete(u: User) {
  deleteTarget.value = u
}

async function handleDelete() {
  if (!deleteTarget.value) return
  try {
    await deleteUser(deleteTarget.value.id)
    deleteTarget.value = null
    await load()
  } catch (e: unknown) {
    // Deleting the last administrator is refused the same way; silence here read as
    // success and the dialog closed over a user that still exists.
    toast.error(getApiError(e, 'Failed to delete user'))
    await load()
  }
}
</script>
