'use client'

import { useState } from 'react'
import { FiSearch } from 'react-icons/fi'
import MediaGrid from '@/components/MediaGrid'
import { api } from '@/lib/api'

export default function SearchPage() {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState([])
  const [loading, setLoading] = useState(false)

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!query.trim()) return

    try {
      setLoading(true)
      const response = await api.get(`/search?q=${encodeURIComponent(query)}`)
      setResults(response.data.media || [])
    } catch (error) {
      console.error('Search failed:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="p-8">
      <h1 className="text-4xl font-bold mb-8">Search</h1>
      
      <form onSubmit={handleSearch} className="mb-8">
        <div className="relative max-w-2xl">
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search for movies, TV shows, documentaries..."
            className="w-full bg-gray-800 text-white px-4 py-3 pl-12 rounded-lg border border-gray-700 focus:outline-none focus:border-primary-500"
          />
          <FiSearch className="absolute left-4 top-1/2 transform -translate-y-1/2 text-gray-400 w-5 h-5" />
        </div>
      </form>

      {loading ? (
        <div className="text-center py-12">Searching...</div>
      ) : results.length > 0 ? (
        <MediaGrid media={results} />
      ) : query ? (
        <div className="text-center py-12 text-gray-400">
          No results found for &quot;{query}&quot;
        </div>
      ) : (
        <div className="text-center py-12 text-gray-400">
          Enter a search query to find media
        </div>
      )}
    </div>
  )
}
