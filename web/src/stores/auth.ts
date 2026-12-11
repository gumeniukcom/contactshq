import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { jwtDecode } from 'jwt-decode'
import { login as apiLogin } from '@/api/auth'
import { exchangeOidcCode as apiExchangeOidc } from '@/api/oidc'
import { getMe } from '@/api/users'
import { getApiError } from '@/api/client'
import type { User, LoginInput } from '@/types'

interface JwtPayload {
  sub: string
  role: string
  exp: number
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  // Set when /users/me fails for a reason other than the session being over: the
  // session is kept, the error is shown, and the next navigation retries the fetch.
  const meError = ref('')
  const token = ref<string | null>(localStorage.getItem('access_token'))

  const isAuthenticated = computed(() => !!token.value)

  const isAdmin = computed(() => {
    if (!token.value) return false
    try {
      const decoded = jwtDecode<JwtPayload>(token.value)
      return decoded.role === 'admin'
    } catch {
      return false
    }
  })

  async function login(input: LoginInput) {
    const { data } = await apiLogin(input)
    token.value = data.access_token
    localStorage.setItem('access_token', data.access_token)
    localStorage.setItem('refresh_token', data.refresh_token)
    await fetchUser()
  }

  // The OIDC sign-in's second half (spec 011, FR-029): the callback page exchanges the
  // one-time code for the same pair password login stores, through the same path — the
  // session that comes out is indistinguishable.
  async function exchangeOidcCode(code: string) {
    const { data } = await apiExchangeOidc(code)
    token.value = data.access_token
    localStorage.setItem('access_token', data.access_token)
    localStorage.setItem('refresh_token', data.refresh_token)
    await fetchUser()
  }

  async function fetchUser() {
    meError.value = ''
    try {
      const { data } = await getMe()
      user.value = data
    } catch (err: unknown) {
      // A 401 that reaches here has already been through the client's refresh detour:
      // the session is over. Anything else is a server hiccup — the session stays and
      // the error surfaces (the login form shows it; the boot guard toasts it and
      // retries on the next navigation). Logging the owner out over a 500 was the
      // silent-logout bug.
      if ((err as { response?: { status?: number } })?.response?.status === 401) {
        logout()
        return
      }
      meError.value = getApiError(err, 'Failed to load your profile')
      throw err
    }
  }

  function logout() {
    user.value = null
    token.value = null
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
  }

  return { user, token, meError, isAuthenticated, isAdmin, login, exchangeOidcCode, fetchUser, logout }
})
