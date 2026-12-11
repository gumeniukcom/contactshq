import { createRouter, createWebHistory } from 'vue-router'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import ErrorView from '@/views/ErrorView.vue'
import { chunkRetryDecision, clearChunkRetry, isChunkLoadError } from './chunk'

const router = createRouter({
  history: createWebHistory('/app/'),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
    },
    {
      // The OIDC sign-in callback (spec 011, FR-029): the server 307s here with a
      // one-time code after the provider round trip. Public like /login — the page
      // itself performs the exchange.
      path: '/auth/callback',
      name: 'oidc-callback',
      component: () => import('@/views/OidcCallbackView.vue'),
    },
    {
      path: '/',
      component: () => import('@/components/layout/AppLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          name: 'dashboard',
          component: () => import('@/views/DashboardView.vue'),
        },
        {
          path: 'contacts',
          name: 'contacts',
          component: () => import('@/views/contacts/ContactListView.vue'),
        },
        {
          path: 'contacts/new',
          name: 'contact-create',
          component: () => import('@/views/contacts/ContactCreateView.vue'),
        },
        {
          path: 'contacts/duplicates',
          name: 'duplicates',
          component: () => import('@/views/contacts/DuplicatesView.vue'),
        },
        {
          path: 'contacts/duplicates/:dupId/merge',
          name: 'contact-merge',
          component: () => import('@/views/contacts/ContactMergeView.vue'),
        },
        {
          // Clicking a contact opens a read-only card: the common intent is to look up a
          // phone number, not to edit twenty inputs.
          path: 'contacts/:id',
          name: 'contact-detail',
          component: () => import('@/views/contacts/ContactViewView.vue'),
        },
        {
          path: 'contacts/:id/edit',
          name: 'contact-edit',
          component: () => import('@/views/contacts/ContactDetailView.vue'),
        },
        {
          path: 'import',
          name: 'import',
          component: () => import('@/views/import-export/ImportView.vue'),
        },
        {
          path: 'export',
          name: 'export',
          component: () => import('@/views/import-export/ExportView.vue'),
        },
        {
          path: 'pipelines',
          name: 'pipelines',
          component: () => import('@/views/pipelines/PipelineListView.vue'),
        },
        {
          path: 'pipelines/new',
          name: 'pipeline-create',
          component: () => import('@/views/pipelines/PipelineCreateView.vue'),
        },
        {
          path: 'pipelines/:id',
          name: 'pipeline-view',
          component: () => import('@/views/pipelines/PipelineViewView.vue'),
        },
        {
          path: 'pipelines/:id/edit',
          name: 'pipeline-edit',
          component: () => import('@/views/pipelines/PipelineDetailView.vue'),
        },
        {
          path: 'backup',
          name: 'backup',
          component: () => import('@/views/backup/BackupView.vue'),
        },
        {
          path: 'credentials',
          name: 'credentials',
          component: () => import('@/views/credentials/CredentialsView.vue'),
        },
        {
          // The screen for connecting a CardDAV provider directly. It existed with no route
          // at all, which made every /sync/providers endpoint unreachable from the UI.
          path: 'sync',
          name: 'sync',
          component: () => import('@/views/sync/SyncView.vue'),
        },
        {
          path: 'sync/conflicts',
          name: 'sync-conflicts',
          component: () => import('@/views/sync/SyncConflictsView.vue'),
        },
        {
          path: 'sync/conflicts/:id',
          name: 'sync-conflict-detail',
          component: () => import('@/views/sync/SyncConflictDetailView.vue'),
        },
        {
          path: 'settings/profile',
          name: 'profile',
          component: () => import('@/views/settings/ProfileView.vue'),
        },
        {
          path: 'settings/password',
          name: 'password',
          component: () => import('@/views/settings/PasswordView.vue'),
        },
        {
          path: 'settings/app-passwords',
          name: 'app-passwords',
          component: () => import('@/views/settings/AppPasswordsView.vue'),
        },
        {
          path: 'settings/setup',
          name: 'setup',
          component: () => import('@/views/settings/SetupView.vue'),
        },
        {
          path: 'settings/google',
          name: 'google-settings',
          component: () => import('@/views/settings/GoogleSettingsView.vue'),
        },
        {
          path: 'settings/sso',
          name: 'sso-settings',
          component: () => import('@/views/settings/SsoSettingsView.vue'),
        },
        {
          path: 'admin/users',
          name: 'admin-users',
          meta: { requiresAdmin: true },
          component: () => import('@/views/admin/AdminUsersView.vue'),
        },
        {
          path: 'admin/users/new',
          name: 'admin-create-user',
          meta: { requiresAdmin: true },
          component: () => import('@/views/admin/AdminCreateUserView.vue'),
        },
        {
          // FR-013: what a non-administrator sees entering an admin route — a 403 in
          // the shell, not a silent redirect that reads as a broken link.
          path: '403',
          name: 'forbidden',
          component: () => import('@/views/ForbiddenView.vue'),
        },
        {
          // FR-013: the general page, reached when a lazy chunk fails twice after a
          // redeploy. Not lazy itself, so it is always in the loaded manifest.
          path: 'error',
          name: 'error',
          component: ErrorView,
        },
        {
          // Without a catch-all, an unknown URL rendered an empty layout with no way back.
          // Inside the layout's children (FR-013: the shell owns its error pages).
          path: ':pathMatch(.*)*',
          name: 'not-found',
          component: () => import('@/views/NotFoundView.vue'),
        },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  const toast = useToast()

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'login' }
  }

  if (to.meta.requiresAdmin && !auth.isAdmin) {
    return { name: 'forbidden' }
  }

  if (auth.isAuthenticated && !auth.user) {
    try {
      await auth.fetchUser()
    } catch {
      // A transient /users/me failure must not log the owner out (the store keeps the
      // session and records the error); the fetch retries on the next navigation,
      // because user is still unset.
      toast.error(auth.meError || 'Failed to load your profile')
    }
  }
})

// FR-013: a redeploy mid-session renames every hashed chunk, and the next
// navigation's lazy import fails. Reload once — the fresh index.html points at
// the new manifest — and only then show the general page.
router.onError((error) => {
  if (!isChunkLoadError(error)) return
  if (chunkRetryDecision() === 'reload') {
    window.location.reload()
    return
  }
  void router.replace({ name: 'error' })
})

router.afterEach(() => {
  // A navigation that completed cleared the deploy the flag was armed for.
  clearChunkRetry()
})

export default router
