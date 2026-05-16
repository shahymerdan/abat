export default function AdminLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-screen">
      <aside className="w-56 bg-gray-900 text-white p-6 flex flex-col gap-4">
        <h2 className="text-lg font-bold mb-4">Admin</h2>
        <a href="/admin/categories" className="hover:text-gray-300">Categories</a>
        <a href="/admin/products" className="hover:text-gray-300">Products</a>
        <a href="/admin/orders" className="hover:text-gray-300">Orders</a>
      </aside>
      <main className="flex-1 p-8 bg-gray-50">{children}</main>
    </div>
  )
}
