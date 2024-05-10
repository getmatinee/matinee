'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { 
  FiHome, 
  FiFilm, 
  FiTv, 
  FiFileText, 
  FiSearch, 
  FiSettings,
  FiLogOut,
  FiUser
} from 'react-icons/fi'
import { useAuth } from '@/contexts/AuthContext'

const productName = process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'

const navigation = [
  { name: 'Home', href: '/', icon: FiHome },
  { name: 'Movies', href: '/movies', icon: FiFilm },
  { name: 'TV Shows', href: '/tv', icon: FiTv },
  { name: 'Documentaries', href: '/documentaries', icon: FiFileText },
  { name: 'Search', href: '/search', icon: FiSearch },
  { name: 'Settings', href: '/settings', icon: FiSettings },
]

export default function Sidebar() {
  const pathname = usePathname()
  const { user, logout } = useAuth()

  return (
    <aside className="w-64 bg-gray-900 border-r border-gray-800 flex flex-col">
      <div className="p-6 border-b border-gray-800">
        <h1 className="text-2xl font-bold text-primary-500">{productName}</h1>
      </div>
      
      <nav className="flex-1 p-4">
        <ul className="space-y-2">
          {navigation.map((item) => {
            const Icon = item.icon
            const isActive = pathname === item.href
            return (
              <li key={item.name}>
                <Link
                  href={item.href}
                  className={`flex items-center space-x-3 px-4 py-3 rounded-lg transition-colors ${
                    isActive
                      ? 'bg-primary-600 text-white'
                      : 'text-gray-300 hover:bg-gray-800 hover:text-white'
                  }`}
                >
                  <Icon className="w-5 h-5" />
                  <span>{item.name}</span>
                </Link>
              </li>
            )
          })}
        </ul>
      </nav>

      <div className="p-4 border-t border-gray-800">
        {user ? (
          <div className="space-y-2">
            <div className="flex items-center space-x-3 px-4 py-2 text-gray-300">
              <FiUser className="w-5 h-5" />
              <span className="text-sm">{user.username}</span>
            </div>
            <button
              onClick={logout}
              className="w-full flex items-center space-x-3 px-4 py-3 rounded-lg text-gray-300 hover:bg-gray-800 hover:text-white transition-colors"
            >
              <FiLogOut className="w-5 h-5" />
              <span>Logout</span>
            </button>
          </div>
        ) : (
          <Link
            href="/login"
            className="block w-full text-center px-4 py-3 rounded-lg bg-primary-600 text-white hover:bg-primary-700 transition-colors"
          >
            Login
          </Link>
        )}
      </div>
    </aside>
  )
}
