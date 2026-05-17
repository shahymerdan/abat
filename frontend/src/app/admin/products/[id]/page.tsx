'use client'
import { useState } from 'react'
import { useParams, useRouter } from 'next/navigation'
import {
  useAdminProduct,
  useAddVariant,
  useDeleteVariant,
  useUploadImage,
} from '@/features/products/api/use-products'

export default function EditProductPage() {
  const { id } = useParams<{ id: string }>()
  const router = useRouter()
  const { data: product, isLoading } = useAdminProduct(id)
  const addVariant = useAddVariant(id)
  const deleteVariant = useDeleteVariant(id)
  const uploadImage = useUploadImage(id)

  const [variant, setVariant] = useState({ size: '', color: '', color_hex: '', stock: '', sku: '' })

  if (isLoading) return <p className="text-gray-500">Loading...</p>
  if (!product) return <p className="text-red-500">Product not found</p>

  const handleAddVariant = async () => {
    if (!variant.size) return
    await addVariant.mutateAsync({
      size: variant.size,
      color: variant.color,
      color_hex: variant.color_hex,
      stock: parseInt(variant.stock) || 0,
      sku: variant.sku,
    })
    setVariant({ size: '', color: '', color_hex: '', stock: '', sku: '' })
  }

  const handleImageUpload = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    const isPrimary = (product.images ?? []).length === 0
    uploadImage.mutate({ file, isPrimary })
  }

  return (
    <div className="max-w-2xl">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold">{product.name}</h1>
        <button onClick={() => router.back()} className="text-sm text-gray-500 hover:text-black">
          ← Back
        </button>
      </div>

      {/* Images */}
      <section className="mb-8">
        <h2 className="text-lg font-semibold mb-3">Images</h2>
        <div className="flex gap-3 flex-wrap mb-3">
          {product.images?.map((img) => (
            <div key={img.id} className="relative">
              <img
                src={`http://178.105.23.209${img.url}`}
                alt=""
                className="w-24 h-24 object-cover rounded border"
              />
              {img.is_primary && (
                <span className="absolute top-1 left-1 bg-black text-white text-xs px-1 rounded">Primary</span>
              )}
            </div>
          ))}
        </div>
        <label className="cursor-pointer inline-block border rounded px-3 py-2 text-sm hover:bg-gray-50">
          {uploadImage.isPending ? 'Uploading...' : '+ Upload Image'}
          <input type="file" accept="image/*" className="hidden" onChange={handleImageUpload} />
        </label>
      </section>

      {/* Variants */}
      <section className="mb-8">
        <h2 className="text-lg font-semibold mb-3">Variants</h2>
        <div className="bg-white rounded shadow divide-y mb-4">
          {product.variants?.length === 0 && (
            <p className="p-3 text-gray-400 text-sm">No variants yet.</p>
          )}
          {product.variants?.map((v) => (
            <div key={v.id} className="flex items-center justify-between p-3">
              <div className="flex gap-4 text-sm">
                <span className="font-medium">{v.size}</span>
                {v.color && <span className="text-gray-500">{v.color}</span>}
                <span className="text-gray-500">Stock: {v.stock}</span>
                {v.sku && <span className="text-gray-400">SKU: {v.sku}</span>}
              </div>
              <button
                onClick={() => deleteVariant.mutate(v.id)}
                className="text-red-500 hover:text-red-700 text-sm"
              >
                Delete
              </button>
            </div>
          ))}
        </div>

        {/* Add variant form */}
        <div className="grid grid-cols-2 gap-3">
          <input
            placeholder="Size (e.g. M, XL, 40)"
            value={variant.size}
            onChange={(e) => setVariant({ ...variant, size: e.target.value })}
            className="border rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-black"
          />
          <input
            placeholder="Color (e.g. Red)"
            value={variant.color}
            onChange={(e) => setVariant({ ...variant, color: e.target.value })}
            className="border rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-black"
          />
          <input
            placeholder="Color hex (e.g. #FF0000)"
            value={variant.color_hex}
            onChange={(e) => setVariant({ ...variant, color_hex: e.target.value })}
            className="border rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-black"
          />
          <input
            placeholder="Stock"
            type="number"
            value={variant.stock}
            onChange={(e) => setVariant({ ...variant, stock: e.target.value })}
            className="border rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-black"
          />
          <input
            placeholder="SKU (optional)"
            value={variant.sku}
            onChange={(e) => setVariant({ ...variant, sku: e.target.value })}
            className="border rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-black"
          />
          <button
            onClick={handleAddVariant}
            disabled={addVariant.isPending}
            className="bg-black text-white px-4 py-2 rounded text-sm hover:bg-gray-800 disabled:opacity-50"
          >
            {addVariant.isPending ? 'Adding...' : 'Add Variant'}
          </button>
        </div>
      </section>
    </div>
  )
}
