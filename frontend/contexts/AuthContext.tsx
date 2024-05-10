'use client'

import { createContext, useContext, useState, useEffect, useMemo, useCallback, useRef, ReactNode } from 'react'
import { api } from '@/lib/api'

interface User {
  id: string
  username: string
  email: string
  is_admin: boolean
}

interface AuthContextType {
  user: User | null
  token: string | null
  login: (username: string, password: string) => Promise<void>
  register: (username: string, email: string, password: string) => Promise<void>
  logout: () => void
  loading: boolean
  needsSetup: boolean
  refreshStatus: () => Promise<void>
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)
  const [needsSetup, setNeedsSetup] = useState<boolean>(true)
  const [checkingStatus, setCheckingStatus] = useState(true)
  const [token, setToken] = useState<string | null>(null)
  const initializedRef = useRef(false)
  const refreshStatusCalledRef = useRef(false)

  const refreshStatus = useCallback(async () => {
    if (refreshStatusCalledRef.current) return // Prevent multiple API calls
    refreshStatusCalledRef.current = true
    try {
      const { data } = await api.get('/auth/status')
      setNeedsSetup(Boolean(data?.needs_setup))
    } catch (error) {
      console.error('Failed to load auth status', error)
    } finally {
      setCheckingStatus(false)
    }
  }, [])

  useEffect(() => {
    if (initializedRef.current) return // Only run once
    initializedRef.current = true
    
    let cancelled = false

    const init = async () => {
      await refreshStatus()
      if (cancelled) return
      
      const storedUser = localStorage.getItem('user')
      const token = localStorage.getItem('token')
      if (storedUser && token) {
        try {
          if (!cancelled) {
            setUser(JSON.parse(storedUser))
            setToken(token)
          }
        } catch (e) {
          if (!cancelled) {
            localStorage.removeItem('user')
            localStorage.removeItem('token')
          }
        }
      }
      if (!cancelled) {
        setLoading(false)
      }
    }
    init()
    
    return () => {
      cancelled = true
    }
  }, [refreshStatus]) // Add refreshStatus back since it's now stable

  const login = useCallback(async (username: string, password: string) => {
    const response = await api.post('/auth/login', { username, password })
    const { token, user } = response.data
    localStorage.setItem('token', token)
    localStorage.setItem('user', JSON.stringify(user))
    setUser(user)
    setToken(token)
    setNeedsSetup(false)
  }, [])

  const register = useCallback(async (username: string, email: string, password: string) => {
    const response = await api.post('/auth/register', { username, email, password })
    const { token, user } = response.data
    localStorage.setItem('token', token)
    localStorage.setItem('user', JSON.stringify(user))
    setUser(user)
    setToken(token)
    setNeedsSetup(false)
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    setUser(null)
    setToken(null)
  }, [])

  const contextValue: AuthContextType = useMemo(() => ({
    user,
    token,
    login,
    register,
    logout,
    loading: loading || checkingStatus,
    needsSetup,
    refreshStatus,
  }), [user, token, login, register, logout, loading, checkingStatus, needsSetup, refreshStatus])

  return (
    <AuthContext.Provider value={contextValue}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}

