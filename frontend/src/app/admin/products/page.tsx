'use client'
import { useRouter } from 'next/navigation'
import { useAdminProducts, useDeleteProduct } from '@/features/products/api/use-products'

export default function AdminProductsPage() {
  const router = useRouter()
  const { data: products, isLoading } = useAdminProducts()
  const deleteProduct = useDeleteProduct()

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold">Products</h1>
        <button
          onClick={() => router.push('/admin/products/new')}
          className="bg-black text-white px-4 py-2 rounded hover:bg-gray-800"
        >
          + Add Product
        </button>
      </div>

      {isLoading ? (
        <p className="text-gray-500">Loading...</p>
      ) : (
        <div className="bg-white rounded shadow divide-y">
          {products?.length === 0 && (
            <p className="p-4 text-gray-400">No products yet.</p>
          )}
          {products?.map((p) => (
            <div key={p.id} className="flex items-center justify-between p-4">
              <div className="flex items-center gap-4">
                {p.images?.[0] && (
                  <img
                    src={`http://178.105.23.209${p.images[0].url}`}
                    alt={p.name}
                    className="w-12 h-12 object-cover rounded"
                  />
                )}
                <div>
                  <p className="font-medium">{p.name}</p>
                  <p className="text-sm text-gray-400">${p.price}</p>
                </div>
              </div>
              <div className="flex gap-3">
                <button
                  onClick={() => router.push(`/admin/products/${p.id}`)}
                  className="text-blue-500 hover:text-blue-700 text-sm"
                >
                  Edit
                </button>
                <button
                  onClick={() => deleteProduct.mutate(p.id)}
                  className="text-red-500 hover:text-red-700 text-sm"
                >
                  Delete
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
