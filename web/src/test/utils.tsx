import type { ReactElement, ReactNode } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router'
import { render } from '@testing-library/react'
import type { User } from '../types'

export const customer: User = {
  id: 1,
  email: 'demo@beer.shop',
  name: '麦芽顾客',
  role: 'CUSTOMER',
  active: true,
  createdAt: '2026-01-01T00:00:00Z',
}

export function createTestQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false, refetchOnWindowFocus: false },
      mutations: { retry: false },
    },
  })
}

export function TestProviders({ children, route = '/' }: { children: ReactNode; route?: string | object }) {
  return (
    <QueryClientProvider client={createTestQueryClient()}>
      <MemoryRouter initialEntries={[route as string]}>{children}</MemoryRouter>
    </QueryClientProvider>
  )
}

export function renderWithProviders(ui: ReactElement, route: string | object = '/') {
  return render(<TestProviders route={route}>{ui}</TestProviders>)
}
