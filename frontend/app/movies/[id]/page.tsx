'use client'

import { useEffect, useState } from 'react'
import { useParams } from 'next/navigation'
import { api } from '@/lib/api'
import MediaPlayer from '@/components/MediaPlayer'
import Image from 'next/image'
import { useAuth } from '@/contexts/AuthContext'

export default function MovieDetailPage() {
  const params = useParams()
  const { user } = useAuth()
  const [movie, setMovie] = useState<any>(null)
  const [loading, setLoading] = useState(true)
  const [streamUrl, setStreamUrl] = useState<string | null>(null)

  useEffect(() => {
    if (params.id) {
      fetchMovie()
    }
  }, [params.id])

  const fetchMovie = async () => {
    try {
      setLoading(true)
      const response = await api.get(`/movies/${params.id}`)
      setMovie(response.data)
      
      // Get stream URL
      const streamResponse = await api.get(`/media/${params.id}/stream`, {
        responseType: 'blob',
      })
      const blob = new Blob([streamResponse.data])
      const url = URL.createObjectURL(blob)
      setStreamUrl(url)
    } catch (error) {
      console.error('Failed to fetch movie:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleTimeUpdate = async (currentTime: number, duration: number) => {
    if (!user || !movie) return

    try {
      const profilesResponse = await api.get('/profiles')
      if (profilesResponse.data.length === 0) return

      const profileId = profilesResponse.data[0].id
      await api.post('/history', {
        profile_id: profileId,
        media_id: movie.id,
        watched_seconds: Math.floor(currentTime),
        total_seconds: Math.floor(duration),
        completed: currentTime >= duration * 0.9,
      })
    } catch (error) {
      console.error('Failed to update watch history:', error)
    }
  }

  if (loading) {
    return (
      <div className="p-8">
        <div className="text-center py-12">Loading...</div>
      </div>
    )
  }

  if (!movie) {
    return (
      <div className="p-8">
        <div className="text-center py-12 text-gray-400">Movie not found</div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-black">
      {/* Hero section with backdrop */}
      {movie.backdrop_url && (
        <div className="relative h-[60vh] w-full">
          <Image
            src={movie.backdrop_url}
            alt={movie.title}
            fill
            className="object-cover opacity-30"
            priority
          />
          <div className="absolute inset-0 bg-gradient-to-b from-transparent via-black/50 to-black" />
        </div>
      )}

      <div className="relative -mt-32 px-8 pb-8">
        <div className="max-w-7xl mx-auto">
          <div className="flex flex-col md:flex-row gap-8">
            {/* Poster */}
            <div className="flex-shrink-0">
              {movie.poster_url ? (
                <div className="relative w-64 h-96 rounded-lg overflow-hidden shadow-2xl">
                  <Image
                    src={movie.poster_url}
                    alt={movie.title}
                    fill
                    className="object-cover"
                  />
                </div>
              ) : (
                <div className="w-64 h-96 bg-gray-800 rounded-lg flex items-center justify-center">
                  No Image
                </div>
              )}
            </div>

            {/* Info */}
            <div className="flex-1">
              <h1 className="text-5xl font-bold mb-4">{movie.title}</h1>
              
              {movie.release_date && (
                <p className="text-gray-400 mb-4">
                  {new Date(movie.release_date).getFullYear()}
                  {movie.duration_minutes && ` • ${movie.duration_minutes} min`}
                </p>
              )}

              {movie.rating_average && (
                <div className="mb-4">
                  <span className="text-2xl font-semibold text-primary-400">
                    {movie.rating_average.toFixed(1)}
                  </span>
                  <span className="text-gray-400 ml-2">/ 10</span>
                </div>
              )}

              {movie.genres && movie.genres.length > 0 && (
                <div className="flex flex-wrap gap-2 mb-6">
                  {movie.genres.map((genre: any) => (
                    <span
                      key={genre.id}
                      className="px-3 py-1 bg-gray-800 rounded-full text-sm"
                    >
                      {genre.name}
                    </span>
                  ))}
                </div>
              )}

              {movie.overview && (
                <p className="text-gray-300 mb-6 leading-relaxed">{movie.overview}</p>
              )}

              {streamUrl && (
                <div className="mt-8">
                  <MediaPlayer
                    src={streamUrl}
                    poster={movie.poster_url}
                    title={movie.title}
                    onTimeUpdate={handleTimeUpdate}
                  />
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
