'use client'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { apiClient } from '@/shared/lib/api'
import type {
  Product,
  ProductListResponse,
  CreateProductRequest,
  CreateVariantRequest,
} from '../types/product'

export function useProducts(params?: Record<string, string>) {
  return useQuery({
    queryKey: ['products', params],
    queryFn: async () => {
      const res = await apiClient.get<ProductListResponse>('/v1/products', { params })
      return res.data
    },
  })
}

export function useProduct(slug: string) {
  return useQuery({
    queryKey: ['products', slug],
    queryFn: async () => {
      const res = await apiClient.get<Product>(`/v1/products/${slug}`)
      return res.data
    },
    enabled: !!slug,
  })
}

export function useAdminProducts() {
  return useQuery({
    queryKey: ['admin-products'],
    queryFn: async () => {
      const res = await apiClient.get<ProductListResponse>('/v1/products?limit=100')
      return res.data.products ?? []
    },
  })
}

export function useAdminProduct(id: string) {
  return useQuery({
    queryKey: ['admin-product', id],
    queryFn: async () => {
      const res = await apiClient.get<Product>(`/v1/admin/products/${id}`)
      return res.data
    },
    enabled: !!id,
  })
}

export function useCreateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (req: CreateProductRequest) =>
      apiClient.post<Product>('/v1/admin/products', req).then((r) => r.data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin-products'] }),
  })
}

export function useDeleteProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => apiClient.delete(`/v1/admin/products/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin-products'] }),
  })
}

export function useAddVariant(productId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (req: CreateVariantRequest) =>
      apiClient.post(`/v1/admin/products/${productId}/variants`, req).then((r) => r.data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin-product', productId] }),
  })
}

export function useDeleteVariant(productId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => apiClient.delete(`/v1/admin/products/variants/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin-product', productId] }),
  })
}

export function useUploadImage(productId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ file, isPrimary }: { file: File; isPrimary: boolean }) => {
      const form = new FormData()
      form.append('image', file)
      form.append('is_primary', String(isPrimary))
      return apiClient.post(`/v1/admin/products/${productId}/images`, form, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin-product', productId] }),
  })
}
