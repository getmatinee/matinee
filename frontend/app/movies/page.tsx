'use client'

import { useEffect, useState } from 'react'
import MediaGrid from '@/components/MediaGrid'
import { api } from '@/lib/api'

export default function MoviesPage() {
  const [movies, setMovies] = useState([])
  const [loading, setLoading] = useState(true)
  const [filters, setFilters] = useState({
    genre: '',
    year: '',
    sort: 'created_at',
    order: 'desc',
  })

  useEffect(() => {
    fetchMovies()
  }, [filters])

  const fetchMovies = async () => {
    try {
      setLoading(true)
      const params = new URLSearchParams({
        type: 'movie',
        ...Object.fromEntries(Object.entries(filters).filter(([_, v]) => v)),
      })
      const response = await api.get(`/movies?${params}`)
      setMovies(response.data.media || [])
    } catch (error) {
      console.error('Failed to fetch movies:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="p-8">
      <div className="flex justify-between items-center mb-8">
        <h1 className="text-4xl font-bold">Movies</h1>
        <div className="flex space-x-4">
          <select
            value={filters.genre}
            onChange={(e) => setFilters({ ...filters, genre: e.target.value })}
            className="bg-gray-800 text-white px-4 py-2 rounded-lg border border-gray-700"
          >
            <option value="">All Genres</option>
          </select>
          <select
            value={filters.sort}
            onChange={(e) => setFilters({ ...filters, sort: e.target.value })}
            className="bg-gray-800 text-white px-4 py-2 rounded-lg border border-gray-700"
          >
            <option value="created_at">Recently Added</option>
            <option value="title">Title</option>
            <option value="release_date">Release Date</option>
            <option value="rating_average">Rating</option>
          </select>
        </div>
      </div>

      {loading ? (
        <div className="text-center py-12">Loading...</div>
      ) : (
        <MediaGrid media={movies} />
      )}
    </div>
  )
}
