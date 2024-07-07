'use client'

import { useState } from 'react'
import Link from 'next/link'
import { FiMenu, FiSearch, FiServer, FiUser } from 'react-icons/fi'
import { useAuth } from '@/contexts/AuthContext'
import ScanNotifications from '@/components/notifications/ScanNotifications'

const productName = process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'

export default function TopBar({ onToggleNav }: { onToggleNav?: () => void }) {
  const { user, logout } = useAuth()
  const [query, setQuery] = useState('')
  const [menuOpen, setMenuOpen] = useState(false)

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
    if (!query.trim()) return
    window.location.href = `/search?q=${encodeURIComponent(query)}`
  }

  return (
    <header className="relative z-40 h-20 border-b border-white/5 px-4 lg:px-6 flex items-center justify-between bg-gradient-to-r from-black/60 to-black/30 backdrop-blur-xl gap-4">
      <button
        type="button"
        className="lg:hidden p-2 rounded-2xl bg-white/5 hover:bg-white/10 transition text-white/80"
        onClick={onToggleNav}
      >
        <FiMenu />
      </button>
      <form onSubmit={handleSearch} className="flex-1 max-w-2xl">
        <div className="flex items-center bg-white/5 rounded-2xl px-4 py-2 border border-white/5 focus-within:border-primary-400 transition">
          <FiSearch className="text-white/50 mr-3" />
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={`Search across ${productName}...`}
            className="bg-transparent flex-1 outline-none text-sm text-white placeholder-white/40"
          />
        </div>
      </form>

      <div className="flex items-center gap-4">
        <StatusIcon icon={<FiServer />} label="Server healthy" />
        {user?.is_admin && <ScanNotifications />}
        <div
          className="relative"
          onMouseEnter={() => setMenuOpen(true)}
          onMouseLeave={() => setMenuOpen(false)}
        >
          <button className="flex items-center gap-3 bg-white/5 hover:bg-white/10 px-4 py-2 rounded-2xl transition relative z-10">
            <div className="w-9 h-9 rounded-full bg-primary-600 flex items-center justify-center text-sm font-semibold uppercase">
              {user?.username?.slice(0, 2)}
            </div>
            <div className="text-left hidden md:block">
              <p className="text-sm font-semibold">{user?.username}</p>
              <p className="text-xs text-white/50">{user?.is_admin ? 'Administrator' : 'User'}</p>
            </div>
            <FiUser className="text-white/50" />
          </button>
          {menuOpen && (
            <div className="absolute right-0 top-full mt-1 bg-[#0b0f1a] border border-white/10 rounded-2xl shadow-2xl w-56 z-[60] py-1"
              onMouseEnter={() => setMenuOpen(true)}
              onMouseLeave={() => setMenuOpen(false)}
            >
              <Link
                href="/settings"
                className="block px-4 py-3 text-sm hover:bg-white/5 rounded-t-2xl transition"
              >
                Settings
              </Link>
              <button
                onClick={logout}
                className="w-full text-left px-4 py-3 text-sm hover:bg-white/5 rounded-b-2xl transition text-red-300"
              >
                Sign out
              </button>
            </div>
          )}
        </div>
      </div>
    </header>
  )
}

function StatusIcon({ icon, label }: { icon: React.ReactNode; label: string }) {
  return (
    <div className="relative group">
      <div className="p-3 rounded-2xl bg-white/5 hover:bg-white/10 transition cursor-pointer text-white/70">
        {icon}
      </div>
      <div className="absolute left-1/2 -translate-x-1/2 top-full mt-2 text-xs text-white/70 bg-black/80 px-3 py-1 rounded-xl opacity-0 group-hover:opacity-100 pointer-events-none">
        {label}
      </div>
    </div>
  )
}

