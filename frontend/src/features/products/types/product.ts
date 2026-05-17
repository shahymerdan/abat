export interface ProductImage {
  id: string
  product_id: string
  url: string
  is_primary: boolean
  sort_order: number
}

export interface Variant {
  id: string
  product_id: string
  size: string
  color: string
  color_hex: string
  stock: number
  sku: string
}

export interface Product {
  id: string
  name: string
  slug: string
  description: string
  price: number
  category_id: string
  is_active: boolean
  images: ProductImage[]
  variants: Variant[]
  created_at: string
  updated_at: string
}

export interface CreateProductRequest {
  name: string
  description: string
  price: number
  category_id: string
  is_active: boolean
}

export interface CreateVariantRequest {
  size: string
  color: string
  color_hex: string
  stock: number
  sku: string
}

export interface ProductListResponse {
  products: Product[]
  total: number
  page: number
}
