'use client'
import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { useCreateProduct } from '@/features/products/api/use-products'
import { useCategories } from '@/features/categories/api/use-categories'

export default function NewProductPage() {
  const router = useRouter()
  const createProduct = useCreateProduct()
  const { data: categories } = useCategories()

  const [form, setForm] = useState({
    name: '',
    description: '',
    price: '',
    category_id: '',
  })
  const [error, setError] = useState('')

  const handleSubmit = async () => {
    setError('')
    if (!form.name || !form.price || !form.category_id) {
      setError('Name, price and category are required')
      return
    }
    try {
      const product = await createProduct.mutateAsync({
        name: form.name,
        description: form.description,
        price: parseFloat(form.price),
        category_id: form.category_id,
        is_active: true,
      })
      router.push(`/admin/products/${product.id}`)
    } catch {
      setError('Failed to create product')
    }
  }

  return (
    <div className="max-w-lg">
      <h1 className="text-2xl font-bold mb-6">New Product</h1>

      {error && <p className="text-red-500 text-sm mb-4">{error}</p>}

      <div className="flex flex-col gap-4">
        <input
          placeholder="Product name"
          value={form.name}
          onChange={(e) => setForm({ ...form, name: e.target.value })}
          className="border rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-black"
        />
        <textarea
          placeholder="Description"
          value={form.description}
          onChange={(e) => setForm({ ...form, description: e.target.value })}
          rows={3}
          className="border rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-black"
        />
        <input
          placeholder="Price (e.g. 29.99)"
          type="number"
          value={form.price}
          onChange={(e) => setForm({ ...form, price: e.target.value })}
          className="border rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-black"
        />
        <select
          value={form.category_id}
          onChange={(e) => setForm({ ...form, category_id: e.target.value })}
          className="border rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-black"
        >
          <option value="">Select category</option>
          {categories?.map((c) => (
            <option key={c.id} value={c.id}>{c.name}</option>
          ))}
        </select>

        <div className="flex gap-3">
          <button
            onClick={handleSubmit}
            disabled={createProduct.isPending}
            className="bg-black text-white px-4 py-2 rounded hover:bg-gray-800 disabled:opacity-50"
          >
            {createProduct.isPending ? 'Creating...' : 'Create Product'}
          </button>
          <button
            onClick={() => router.back()}
            className="border px-4 py-2 rounded hover:bg-gray-50"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
  )
}
