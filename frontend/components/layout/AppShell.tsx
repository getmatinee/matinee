'use client'

import { useEffect, useState, useRef } from 'react'
import { usePathname, useRouter } from 'next/navigation'
import { useAuth } from '@/contexts/AuthContext'
import Navigation from './Navigation'
import TopBar from './TopBar'
import LibraryWizard from '@/components/libraries/LibraryWizard'

const productName = process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'

export default function AppShell({ children }: { children: React.ReactNode }) {
  const { user, loading, needsSetup } = useAuth()
  const pathname = usePathname()
  const router = useRouter()
  const [mobileNavOpen, setMobileNavOpen] = useState(false)
  const [libraryWizardOpen, setLibraryWizardOpen] = useState(false)
  const [editingLibrary, setEditingLibrary] = useState<any | null>(null)
  const navigationHandledRef = useRef(false)

  const isAuthRoute = pathname?.startsWith('/login')

  useEffect(() => {
    if (loading) return
    if (navigationHandledRef.current) return // Prevent multiple navigations
    
    if (needsSetup && !isAuthRoute) {
      navigationHandledRef.current = true
      router.push('/login')
      return
    }
    if (!user && !needsSetup && !isAuthRoute) {
      navigationHandledRef.current = true
      router.push('/login')
      return
    }
    if (user && isAuthRoute) {
      navigationHandledRef.current = true
      router.push('/')
      return
    }
    
    // Reset navigation flag after a delay to allow re-navigation if needed
    const timer = setTimeout(() => {
      navigationHandledRef.current = false
    }, 1000)
    
    return () => {
      clearTimeout(timer)
    }
  }, [user, loading, isAuthRoute, router, needsSetup])

  if (loading) {
    return (
      <div className="min-h-screen bg-black flex items-center justify-center text-white">
        <div className="animate-pulse text-lg tracking-widest">{productName.toUpperCase()}</div>
      </div>
    )
  }

  if (isAuthRoute || needsSetup) {
    return <>{children}</>
  }

  if (!user) {
    return null
  }

  const handleAddLibrary = () => {
    setMobileNavOpen(false)
    setEditingLibrary(null)
    setLibraryWizardOpen(true)
  }

  return (
    <div className="h-screen bg-[#030712] text-white flex">
      <div className="hidden lg:flex">
        <Navigation onAddLibrary={handleAddLibrary} />
      </div>
      <div className="flex-1 flex flex-col">
        <TopBar onToggleNav={() => setMobileNavOpen(true)} />
        <main className="flex-1 overflow-y-auto bg-gradient-to-b from-[#050910] via-[#050505] to-black p-4 md:p-6">
          {children}
        </main>
      </div>
      {mobileNavOpen && (
        <div className="fixed inset-0 z-50 lg:hidden">
          <div className="absolute inset-0 bg-black/60 backdrop-blur-sm" onClick={() => setMobileNavOpen(false)} />
          <div className="absolute inset-y-0 left-0 z-10">
            <Navigation 
              isMobile 
              onClose={() => setMobileNavOpen(false)}
              onAddLibrary={handleAddLibrary}
            />
          </div>
        </div>
      )}
      <LibraryWizard
        open={libraryWizardOpen}
        onClose={() => {
          setLibraryWizardOpen(false)
          setEditingLibrary(null)
        }}
        onCreated={() => {
          setLibraryWizardOpen(false)
          setEditingLibrary(null)
          // Trigger a custom event to refresh libraries in Navigation
          window.dispatchEvent(new CustomEvent('libraryChanged'))
        }}
        library={editingLibrary}
      />
    </div>
  )
}
