import { beforeEach, describe, expect, it, vi } from 'vitest'
import { AxiosError, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient, getErrorMessage } from '../lib/api'
import { authApi, catalogApi } from '../api'
import { useAuthStore } from '../store/auth'
import type { ApiErrorBody } from '../types'
import { customer } from './utils'

function throwApiError(config: InternalAxiosRequestConfig, status: number, data: ApiErrorBody): never {
  const response: AxiosResponse<ApiErrorBody> = { data, status, statusText: String(status), headers: {}, config }
  throw new AxiosError(data.message, String(status), config, undefined, response)
}

describe('API 鉴权与错误处理', () => {
  beforeEach(() => {
    localStorage.clear()
    useAuthStore.getState().clearAuth()
  })

  it('为受保护请求集中注入 Bearer token，并保留 lowerCamelCase 查询', async () => {
    useAuthStore.getState().setAuth('test-token', customer)
    const adapter = vi.fn(async (config) => ({
      data: { items: [], total: 0, page: config.params.page, pageSize: config.params.pageSize },
      status: 200, statusText: 'OK', headers: {}, config,
    }))
    apiClient.defaults.adapter = adapter
    const result = await catalogApi.products({ page: 2, pageSize: 12, sort: 'price_asc' })
    expect(adapter).toHaveBeenCalledOnce()
    const config = adapter.mock.calls[0][0]
    expect(config.headers?.Authorization).toBe('Bearer test-token')
    expect(config.baseURL).toBe('/api/v1')
    expect(config.params).toMatchObject({ page: 2, pageSize: 12, sort: 'price_asc' })
    expect(result.page).toBe(2)
  })

  it('401 清除登录态并广播跳登录事件', async () => {
    useAuthStore.getState().setAuth('expired-token', customer)
    const listener = vi.fn()
    window.addEventListener('malt:unauthorized', listener)
    apiClient.defaults.adapter = async (config) => throwApiError(config, 401, { code: 401, reason: 'UNAUTHORIZED', message: '登录已过期', metadata: {} })
    await expect(catalogApi.product(1)).rejects.toMatchObject({ response: { status: 401 } })
    expect(useAuthStore.getState().accessToken).toBeNull()
    expect(useAuthStore.getState().user).toBeNull()
    expect(listener).toHaveBeenCalledOnce()
    window.removeEventListener('malt:unauthorized', listener)
  })

  it('公开登录失败不会触发全局退出', async () => {
    const listener = vi.fn()
    window.addEventListener('malt:unauthorized', listener)
    apiClient.defaults.adapter = async (config) => throwApiError(config, 401, { code: 401, reason: 'LOGIN_FAILED', message: '邮箱或密码不正确', metadata: {} })
    await expect(authApi.login({ email: 'bad@example.com', password: 'incorrect' })).rejects.toBeDefined()
    expect(listener).not.toHaveBeenCalled()
    window.removeEventListener('malt:unauthorized', listener)
  })

  it('优先展示 Kratos message，网络错误有可读反馈', async () => {
    apiClient.defaults.adapter = async (config) => throwApiError(config, 409, { code: 409, reason: 'INSUFFICIENT_STOCK', message: '库存不足', metadata: {} })
    const error = await catalogApi.product(1).catch((value: unknown) => value)
    expect(getErrorMessage(error)).toBe('库存不足')
    expect(getErrorMessage(new Error('自定义错误'))).toBe('自定义错误')
  })
})
