'use client'
import { useState } from 'react'
import { useCategories, useCreateCategory, useDeleteCategory } from '@/features/categories/api/use-categories'

export default function CategoriesPage() {
  const { data: categories, isLoading } = useCategories()
  const createCategory = useCreateCategory()
  const deleteCategory = useDeleteCategory()
  const [name, setName] = useState('')

  const handleCreate = async () => {
    if (!name.trim()) return
    await createCategory.mutateAsync({ name: name.trim() })
    setName('')
  }

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Categories</h1>

      {/* Create form */}
      <div className="flex gap-3 mb-8">
        <input
          type="text"
          value={name}
          onChange={e => setName(e.target.value)}
          placeholder="Category name"
          className="border rounded px-3 py-2 w-64 focus:outline-none focus:ring-2 focus:ring-black"
          onKeyDown={e => e.key === 'Enter' && handleCreate()}
        />
        <button
          onClick={handleCreate}
          disabled={createCategory.isPending}
          className="bg-black text-white px-4 py-2 rounded hover:bg-gray-800 disabled:opacity-50"
        >
          {createCategory.isPending ? 'Adding...' : 'Add Category'}
        </button>
      </div>

      {/* List */}
      {isLoading ? (
        <p className="text-gray-500">Loading...</p>
      ) : (
        <div className="bg-white rounded shadow divide-y">
          {categories?.length === 0 && (
            <p className="p-4 text-gray-400">No categories yet.</p>
          )}
          {categories?.map(cat => (
            <div key={cat.id} className="flex items-center justify-between p-4">
              <div>
                <p className="font-medium">{cat.name}</p>
                <p className="text-sm text-gray-400">/{cat.slug}</p>
              </div>
              <button
                onClick={() => deleteCategory.mutate(cat.id)}
                className="text-red-500 hover:text-red-700 text-sm"
              >
                Delete
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
