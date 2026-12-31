import axios, { AxiosError } from 'axios'
import { useAuthStore } from '../store/auth'
import type { ApiErrorBody } from '../types'

export const apiClient = axios.create({
  baseURL: (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, ''),
  timeout: 15_000,
  headers: { 'Content-Type': 'application/json' },
})

apiClient.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken
  if (token) config.headers.set('Authorization', `Bearer ${token}`)
  return config
})

apiClient.interceptors.response.use(
  (response) => response,
  (error: AxiosError<ApiErrorBody>) => {
    const requestUrl = error.config?.url || ''
    const isPublicAuthRequest = /\/auth\/(login|register)$/.test(requestUrl)
    if (error.response?.status === 401 && !isPublicAuthRequest) {
      useAuthStore.getState().clearAuth()
      window.dispatchEvent(new CustomEvent('malt:unauthorized'))
    }
    return Promise.reject(error)
  },
)

export function getErrorMessage(error: unknown, fallback = '操作未完成，请稍后重试'): string {
  if (axios.isAxiosError<ApiErrorBody>(error)) {
    if (error.response?.data?.message) return error.response.data.message
    if (error.code === 'ECONNABORTED') return '请求超时，请检查网络后重试'
    if (!error.response) return '暂时无法连接服务，请检查网络后重试'
  }
  if (error instanceof Error && error.message) return error.message
  return fallback
}
