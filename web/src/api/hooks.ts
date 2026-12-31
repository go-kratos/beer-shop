import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { addressApi, adminApi, authApi, cartApi, catalogApi, orderApi } from './index'
import { queryKeys } from './keys'
import { useAuthStore } from '../store/auth'
import type { AddressInput, CheckoutInput, OrderStatus, PageQuery, ProductInput, ProductQuery } from '../types'

export function useProducts(params: ProductQuery) {
  return useQuery({ queryKey: queryKeys.products(params), queryFn: () => catalogApi.products(params) })
}

export function useProduct(id: number | string) {
  return useQuery({ queryKey: queryKeys.product(id), queryFn: () => catalogApi.product(id) })
}

export function useProductStyles() {
  return useQuery({ queryKey: queryKeys.styles, queryFn: catalogApi.styles, staleTime: 5 * 60_000 })
}

export function useSession() {
  const token = useAuthStore((state) => state.accessToken)
  const setUser = useAuthStore((state) => state.setUser)
  return useQuery({
    queryKey: ['session', token],
    queryFn: async () => {
      const result = await authApi.me()
      setUser(result.user)
      return result.user
    },
    enabled: Boolean(token),
    staleTime: 60_000,
  })
}

export function useCart() {
  const token = useAuthStore((state) => state.accessToken)
  return useQuery({ queryKey: queryKeys.cart, queryFn: cartApi.get, enabled: Boolean(token) })
}

export function useCartMutation<TVariables>(mutationFn: (variables: TVariables) => ReturnType<typeof cartApi.get>) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn,
    onSuccess: (cart) => {
      queryClient.setQueryData(queryKeys.cart, cart)
      void queryClient.invalidateQueries({ queryKey: ['products'] })
      void queryClient.invalidateQueries({ queryKey: ['product'] })
    },
  })
}

export const useAddCartItem = () =>
  useCartMutation((data: { productId: number; quantity: number }) => cartApi.add(data))
export const useUpdateCartItem = () =>
  useCartMutation((data: { productId: number; quantity: number }) => cartApi.update(data.productId, data.quantity))
export const useRemoveCartItem = () => useCartMutation((productId: number) => cartApi.remove(productId))
export const useClearCart = () => useCartMutation(() => cartApi.clear())

export function useAddresses() {
  const token = useAuthStore((state) => state.accessToken)
  return useQuery({ queryKey: queryKeys.addresses, queryFn: addressApi.list, enabled: Boolean(token) })
}

export function useAddressMutation() {
  const queryClient = useQueryClient()
  const invalidate = () => void queryClient.invalidateQueries({ queryKey: queryKeys.addresses })
  return {
    create: useMutation({ mutationFn: (data: AddressInput) => addressApi.create(data), onSuccess: invalidate }),
    update: useMutation({
      mutationFn: ({ id, data }: { id: number; data: AddressInput }) => addressApi.update(id, data),
      onSuccess: invalidate,
    }),
    remove: useMutation({ mutationFn: (id: number) => addressApi.remove(id), onSuccess: invalidate }),
    setDefault: useMutation({ mutationFn: (id: number) => addressApi.setDefault(id), onSuccess: invalidate }),
  }
}

export function useOrders(params: PageQuery) {
  const token = useAuthStore((state) => state.accessToken)
  return useQuery({ queryKey: queryKeys.orders(params), queryFn: () => orderApi.list(params), enabled: Boolean(token) })
}

export function useOrder(id: number | string, admin = false) {
  const token = useAuthStore((state) => state.accessToken)
  return useQuery({
    queryKey: admin ? queryKeys.adminOrder(id) : queryKeys.order(id),
    queryFn: () => (admin ? adminApi.order(id) : orderApi.detail(id)),
    enabled: Boolean(token),
  })
}

export function useCheckout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CheckoutInput) => orderApi.checkout(data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.cart })
      void queryClient.invalidateQueries({ queryKey: ['orders'] })
      void queryClient.invalidateQueries({ queryKey: ['products'] })
      void queryClient.invalidateQueries({ queryKey: ['admin'] })
    },
  })
}

export function useOrderAction() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['orders'] })
    void queryClient.invalidateQueries({ queryKey: ['order'] })
    void queryClient.invalidateQueries({ queryKey: ['products'] })
    void queryClient.invalidateQueries({ queryKey: ['admin'] })
  }
  return {
    pay: useMutation({ mutationFn: (id: number) => orderApi.pay(id), onSuccess: invalidate }),
    cancel: useMutation({ mutationFn: (id: number) => orderApi.cancel(id), onSuccess: invalidate }),
    advance: useMutation({
      mutationFn: ({ id, status }: { id: number; status: OrderStatus }) => adminApi.updateOrderStatus(id, status),
      onSuccess: invalidate,
    }),
  }
}

export function useAdminDashboard() {
  return useQuery({ queryKey: queryKeys.adminDashboard, queryFn: adminApi.dashboard })
}

export function useAdminProducts(params: PageQuery) {
  return useQuery({ queryKey: queryKeys.adminProducts(params), queryFn: () => adminApi.products(params) })
}

export function useAdminProduct(id: number | string) {
  return useQuery({
    queryKey: queryKeys.adminProduct(id),
    queryFn: () => adminApi.product(id),
    enabled: id !== '',
  })
}

export function useProductMutation() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['products'] })
    void queryClient.invalidateQueries({ queryKey: ['admin'] })
  }
  return {
    create: useMutation({ mutationFn: (data: ProductInput) => adminApi.createProduct(data), onSuccess: invalidate }),
    update: useMutation({
      mutationFn: ({ id, data }: { id: number; data: ProductInput }) => adminApi.updateProduct(id, data),
      onSuccess: invalidate,
    }),
    archive: useMutation({ mutationFn: (id: number) => adminApi.archiveProduct(id), onSuccess: invalidate }),
  }
}

export function useAdminOrders(params: PageQuery & { status?: OrderStatus }) {
  return useQuery({ queryKey: queryKeys.adminOrders(params), queryFn: () => adminApi.orders(params) })
}

export function useAdminUsers(params: PageQuery) {
  return useQuery({ queryKey: queryKeys.adminUsers(params), queryFn: () => adminApi.users(params) })
}

export function useSetUserActive() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, active }: { id: number; active: boolean }) => adminApi.setUserActive(id, active),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['admin', 'users'] })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminDashboard })
    },
  })
}
