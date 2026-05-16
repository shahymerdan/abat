export interface Category {
  id: string
  name: string
  slug: string
  parent_id: string | null
  image_url: string | null
  sort_order: number
  children?: Category[]
  created_at: string
  updated_at: string
}

export interface CreateCategoryRequest {
  name: string
  parent_id?: string | null
  sort_order?: number
}
