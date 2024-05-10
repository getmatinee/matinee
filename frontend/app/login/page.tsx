'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import { useAuth } from '@/contexts/AuthContext'

const productName = process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'

export default function LoginPage() {
  const { login, register, needsSetup } = useAuth()
  const [isLogin, setIsLogin] = useState(true)
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const router = useRouter()

  useEffect(() => {
    if (needsSetup) {
      setIsLogin(false)
    }
  }, [needsSetup])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      if (!needsSetup && isLogin) {
        await login(username, password)
      } else {
        if (!email) {
          setError('Email is required')
          setLoading(false)
          return
        }
        await register(username, email, password)
      }
      router.push('/')
    } catch (err: any) {
      setError(err.response?.data?.error || 'An error occurred')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex items-center justify-center min-h-screen bg-black">
      <div className="w-full max-w-md p-8 bg-gray-900 rounded-lg border border-gray-800">
        <h1 className="text-3xl font-bold mb-2 text-center">
          {needsSetup ? 'Create Admin Account' : isLogin ? 'Login' : 'Register'}
        </h1>
        <p className="text-gray-400 text-center mb-8">
          {needsSetup
            ? `Welcome to ${productName}. Create the first admin to start building your server.`
            : isLogin
            ? `Welcome back to ${productName}`
            : 'Create your account'}
        </p>

        {error && (
          <div className="mb-4 p-3 bg-red-900/50 border border-red-700 rounded text-red-200 text-sm">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium mb-2">Username</label>
            <input
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              required
              className="w-full bg-gray-800 text-white px-4 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-primary-500"
            />
          </div>

          {(!isLogin || needsSetup) && (
            <div>
              <label className="block text-sm font-medium mb-2">Email</label>
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                className="w-full bg-gray-800 text-white px-4 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-primary-500"
              />
            </div>
          )}

          <div>
            <label className="block text-sm font-medium mb-2">Password</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              minLength={8}
              className="w-full bg-gray-800 text-white px-4 py-2 rounded-lg border border-gray-700 focus:outline-none focus:border-primary-500"
            />
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full bg-primary-600 text-white py-2 rounded-lg font-semibold hover:bg-primary-700 transition-colors disabled:opacity-50"
          >
            {loading
              ? 'Please wait...'
              : !needsSetup && isLogin
              ? 'Login'
              : needsSetup
              ? 'Create Admin'
              : 'Register'}
          </button>
        </form>

        {!needsSetup && (
          <div className="mt-6 text-center">
            <button
              onClick={() => {
                setIsLogin(!isLogin)
                setError('')
              }}
              className="text-primary-400 hover:text-primary-300 text-sm"
            >
              {isLogin ? "Don't have an account? Register" : 'Already have an account? Login'}
            </button>
          </div>
        )}
      </div>
    </div>
  )
}