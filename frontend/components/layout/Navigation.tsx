'use client'

import { useEffect, useState, useRef } from 'react'
import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { FiFilm, FiLayers, FiMenu, FiMusic, FiPlusCircle, FiSettings, FiTv } from 'react-icons/fi'
import { api } from '@/lib/api'
import { useAuth } from '@/contexts/AuthContext'

const productName = process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'

type Library = {
  id: string
  name: string
  library_type: string
}

const typeIcons: Record<string, JSX.Element> = {
  movie: <FiFilm className="w-4 h-4" />,
  tv: <FiTv className="w-4 h-4" />,
  music: <FiMusic className="w-4 h-4" />,
  other: <FiLayers className="w-4 h-4" />,
  photos: <FiLayers className="w-4 h-4" />,
}

interface NavigationProps {
  isMobile?: boolean
  onClose?: () => void
  onAddLibrary?: () => void
}

export default function Navigation({ isMobile = false, onClose, onAddLibrary }: NavigationProps) {
  const [libraries, setLibraries] = useState<Library[]>([])
  const [collapsed, setCollapsed] = useState(false)
  const pathname = usePathname()
  const { user } = useAuth()
  const fetchingRef = useRef(false)

  useEffect(() => {
    let cancelled = false

    const loadLibraries = async () => {
      if (fetchingRef.current) return
      fetchingRef.current = true
      try {
        const { data } = await api.get('/libraries')
        if (!cancelled) {
          setLibraries(data || [])
        }
      } catch (error) {
        if (!cancelled) {
          console.error('Failed to load libraries', error)
        }
      } finally {
        fetchingRef.current = false
      }
    }

    loadLibraries()
    
    // Listen for library changes
    const handleLibraryChange = () => {
      if (!cancelled) {
        loadLibraries()
      }
    }
    
    window.addEventListener('libraryChanged', handleLibraryChange)
    return () => {
      cancelled = true
      fetchingRef.current = false
      window.removeEventListener('libraryChanged', handleLibraryChange)
    }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const collapsedWidth = collapsed && !isMobile ? 'w-20' : 'w-72'
  const baseClasses = isMobile
    ? 'w-72 h-full'
    : `${collapsedWidth} hidden lg:flex flex-col`

  return (
    <aside className={`bg-[#0b0f1a]/90 border-r border-white/5 backdrop-blur-xl text-white ${baseClasses}`}>
      <div className="flex items-center justify-between px-5 py-4 border-b border-white/5">
        <div className="font-extrabold tracking-widest text-lg">{collapsed && !isMobile ? productName.substring(0, 2).toUpperCase() : productName.toUpperCase()}</div>
        {isMobile ? (
          <button onClick={onClose} className="p-2 rounded-lg bg-white/5 hover:bg-white/10 transition">
            Close
          </button>
        ) : (
          <button
            onClick={() => setCollapsed((prev) => !prev)}
            className="p-2 rounded-lg bg-white/5 hover:bg-white/10 transition"
          >
            <FiMenu />
          </button>
        )}
      </div>

      <nav className="p-4 space-y-6 overflow-y-auto h-[calc(100vh-80px)]">
        <div>
          <NavLink 
            href="/" 
            collapsed={collapsed && !isMobile} 
            icon={<FiLayers className="w-4 h-4" />} 
            onClick={isMobile ? onClose : undefined}
          >
            Home
          </NavLink>
          <p className="text-xs uppercase tracking-widest text-white/40 mb-3 mt-4">
            {collapsed && !isMobile ? '' : 'Libraries'}
          </p>
          <ul className="space-y-1">
            {libraries.map((library) => {
              const isActive = pathname?.includes(`/libraries/${library.id}`)
              return (
                <li key={library.id}>
                  <Link
                    href={`/libraries/${library.id}`}
                    onClick={isMobile ? onClose : undefined}
                    className={`flex items-center gap-3 px-3 py-2 rounded-xl text-sm transition-colors ${
                      isActive ? 'bg-primary-500/20 text-white' : 'text-white/70 hover:bg-white/5'
                    }`}
                  >
                    {typeIcons[library.library_type] || typeIcons.other}
                    {(!collapsed || isMobile) && <span>{library.name}</span>}
                  </Link>
                </li>
              )
            })}
            {libraries.length === 0 && !collapsed && (
              <li className="text-xs text-white/40 px-3 py-2">No libraries yet</li>
            )}
          </ul>
          {user?.is_admin && (
            <button
              onClick={() => {
                onAddLibrary?.()
                onClose?.()
              }}
              className="mt-3 flex items-center gap-3 px-3 py-2 rounded-xl text-sm bg-white/5 hover:bg-white/10 transition w-full text-left"
            >
              <FiPlusCircle className="w-4 h-4 text-primary-400" />
              {(!collapsed || isMobile) && <span>Add Library</span>}
            </button>
          )}
        </div>

        <div className="space-y-1">
          <p className="text-xs uppercase tracking-widest text-white/40 mb-3">
            {collapsed && !isMobile ? '' : 'Quick Access'}
          </p>
          <NavLink href="/watchlist" collapsed={collapsed && !isMobile} icon={<FiLayers className="w-4 h-4" />} onClick={isMobile ? onClose : undefined}>
            Watchlist
          </NavLink>
          <NavLink href="/playlists" collapsed={collapsed && !isMobile} icon={<FiMusic className="w-4 h-4" />} onClick={isMobile ? onClose : undefined}>
            Playlists
          </NavLink>
          <NavLink href="/settings" collapsed={collapsed && !isMobile} icon={<FiSettings className="w-4 h-4" />} onClick={isMobile ? onClose : undefined}>
            Settings
          </NavLink>
        </div>
      </nav>
    </aside>
  )
}

function NavLink({
  href,
  children,
  collapsed,
  icon,
  onClick,
}: {
  href: string
  children: React.ReactNode
  collapsed: boolean
  icon: React.ReactNode
  onClick?: () => void
}) {
  const pathname = usePathname()
  const isActive = pathname === href
  return (
    <Link
      href={href}
      onClick={onClick}
      className={`flex items-center gap-3 px-3 py-2 rounded-xl text-sm transition-colors ${
        isActive ? 'bg-primary-500/20 text-white' : 'text-white/70 hover:bg-white/5'
      }`}
    >
      {icon}
      {!collapsed && <span>{children}</span>}
    </Link>
  )
}
