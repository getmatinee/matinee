'use client'

import Link from 'next/link'
import Image from 'next/image'
import { FiCheckCircle } from 'react-icons/fi'
import { API_BASE_URL } from '@/lib/api'
import { useAuth } from '@/contexts/AuthContext'

interface Media {
  id: string
  title: string
  poster_url?: string
  backdrop_url?: string
  release_date?: string
  rating_average?: number
  media_type: string
  playback_state?: {
    watched: boolean
    current_time_seconds?: number
  }
}

interface MediaGridProps {
  media: Media[]
  onPlay?: (item: Media) => void // Optional callback for direct play
}

export default function MediaGrid({ media, onPlay }: MediaGridProps) {
  const { token } = useAuth()
  if (media.length === 0) {
    return (
      <div className="text-center py-12 text-gray-400">
        No media found
      </div>
    )
  }

  const handleClick = (e: React.MouseEvent, item: Media) => {
    // If onPlay callback is provided and item has playback state, use direct play
    // This includes items from Recently Played (which have media_file_id)
    if (onPlay && item.playback_state) {
      e.preventDefault()
      e.stopPropagation()
      onPlay(item)
      return
    }
    // Otherwise, let the Link handle navigation normally
  }

  return (
    <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-6">
      {media.map((item) => (
        <Link
          key={item.id}
          href={`/${item.media_type === 'tv_series' ? 'tv' : item.media_type === 'movie' ? 'movies' : 'documentaries'}/${item.id}`}
          className="group relative"
          onClick={(e) => handleClick(e, item)}
        >
          <div className="aspect-[2/3] relative rounded-lg overflow-hidden bg-gray-800">
            {item.poster_url ? (
              <Image
                src={
                  item.poster_url.startsWith('http')
                    ? item.poster_url
                    : token
                    ? `${API_BASE_URL}${item.poster_url}?token=${token}`
                    : `${API_BASE_URL}${item.poster_url}`
                }
                alt={item.title}
                fill
                className="object-cover group-hover:scale-105 transition-transform"
                sizes="(max-width: 640px) 50vw, (max-width: 1024px) 33vw, 20vw"
                unoptimized
              />
            ) : (
              <div className="w-full h-full flex items-center justify-center text-gray-500">
                No Image
              </div>
            )}
            <div className="absolute inset-0 bg-black/0 group-hover:bg-black/40 transition-colors" />
            {item.playback_state?.watched && (
              <div className="absolute top-2 left-2 p-1.5 rounded-full">
                <FiCheckCircle className="w-4 h-4 text-white" />
              </div>
            )}
            {item.rating_average && (
              <div className="absolute top-2 right-2 bg-black/70 px-2 py-1 rounded text-sm font-semibold">
                {item.rating_average.toFixed(1)}
              </div>
            )}
            {item.playback_state?.current_time_seconds && item.playback_state.current_time_seconds > 0 && !item.playback_state.watched && (
              <div className="absolute bottom-0 left-0 right-0 h-1 bg-gray-700">
                <div
                  className="h-full bg-primary-500 transition-all"
                  style={{ width: '10%' }} // Simplified - would need duration to calculate properly
                />
              </div>
            )}
          </div>
          <div className="mt-2">
            <h3 className="font-semibold text-sm line-clamp-2 group-hover:text-primary-400 transition-colors">
              {item.title}
            </h3>
            {item.release_date && (
              <p className="text-xs text-gray-400 mt-1">
                {new Date(item.release_date).getFullYear()}
              </p>
            )}
          </div>
        </Link>
      ))}
    </div>
  )
}
