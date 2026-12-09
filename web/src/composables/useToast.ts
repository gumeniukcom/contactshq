import { toast } from 'vue-sonner'

// The composable keeps the API the 41 call sites use (FR-004): success/error/info.
// vue-sonner renders them; success auto-dismisses in 4 s, error persists until
// dismissed (FR-014, spec 008 FR-080's split).
export function useToast() {
  return {
    success: (message: string) => void toast.success(message),
    error: (message: string) => void toast.error(message, { duration: Infinity }),
    info: (message: string) => void toast.info(message),
  }
}
