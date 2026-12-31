import { create } from 'zustand'
import { createJSONStorage, persist } from 'zustand/middleware'
import type { User } from '../types'

interface AuthState {
  accessToken: string | null
  user: User | null
  setAuth: (accessToken: string, user: User) => void
  setUser: (user: User) => void
  clearAuth: () => void
}

// Token 的唯一读写入口；业务组件不得直接操作 localStorage 中的凭证。
export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      user: null,
      setAuth: (accessToken, user) => set({ accessToken, user }),
      setUser: (user) => set({ user }),
      clearAuth: () => set({ accessToken: null, user: null }),
    }),
    {
      name: 'malt.auth',
      version: 1,
      storage: createJSONStorage(() => localStorage),
      partialize: ({ accessToken, user }) => ({ accessToken, user }),
    },
  ),
)
