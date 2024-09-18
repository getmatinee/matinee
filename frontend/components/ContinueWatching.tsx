'use client'

import { useEffect, useState, useRef } from 'react'
import { useAuth } from '@/contexts/AuthContext'
import { api } from '@/lib/api'
import Link from 'next/link'
import Image from 'next/image'

interface ContinueItem {
  id: string
  media_id: string
  watched_seconds: number
  total_seconds?: number
  title: string
  poster_url?: string
  media_type: string
}

export default function ContinueWatching() {
  const { user } = useAuth()
  const [items, setItems] = useState<ContinueItem[]>([])
  const [loading, setLoading] = useState(true)
  const fetchingRef = useRef(false)

  useEffect(() => {
    if (!user?.id) {
      setItems([])
      setLoading(false)
      return
    }

    if (fetchingRef.current) return
    fetchingRef.current = true

    let cancelled = false

    const fetchContinueWatching = async () => {
      try {
        // Get first profile for now - in production, you'd select active profile
        const profilesResponse = await api.get('/profiles')
        if (cancelled) {
          fetchingRef.current = false
          return
        }
        
        const profileList = Array.isArray(profilesResponse.data)
          ? profilesResponse.data
          : Array.isArray(profilesResponse.data?.profiles)
          ? profilesResponse.data.profiles
          : []
        if (profileList.length === 0) {
          if (!cancelled) {
            setItems([])
            setLoading(false)
            fetchingRef.current = false
          }
          return
        }

        const profileId = profileList[0].id
        const response = await api.get(`/history/continue?profile_id=${profileId}`)
        if (!cancelled) {
          setItems(response.data || [])
          setLoading(false)
          fetchingRef.current = false
        }
      } catch (error) {
        if (!cancelled) {
          console.error('Failed to fetch continue watching:', error)
          setLoading(false)
          fetchingRef.current = false
        }
      }
    }

    fetchContinueWatching()
    
    return () => {
      cancelled = true
      fetchingRef.current = false
    }
  }, [user?.id]) // Only depend on user.id, not the entire user object

  if (loading || items.length === 0) return null

  const getProgress = (watched: number, total?: number) => {
    if (!total) return 0
    return Math.min((watched / total) * 100, 100)
  }

  return (
    <section className="mb-12">
      <h2 className="text-2xl font-semibold mb-4">Continue Watching</h2>
      <div className="flex space-x-4 overflow-x-auto pb-4 scrollbar-hide">
        {items.map((item) => {
          const progress = getProgress(item.watched_seconds, item.total_seconds)
          const mediaPath = item.media_type === 'tv_series' ? '/tv' : 
                           item.media_type === 'movie' ? '/movies' : 
                           '/documentaries'
          
          return (
            <Link
              key={item.id}
              href={`${mediaPath}/${item.media_id}`}
              className="flex-shrink-0 w-64 group"
            >
              <div className="relative aspect-video rounded-lg overflow-hidden bg-gray-800">
                {item.poster_url ? (
                  <Image
                    src={item.poster_url}
                    alt={item.title}
                    fill
                    className="object-cover group-hover:scale-105 transition-transform"
                    sizes="256px"
                  />
                ) : (
                  <div className="w-full h-full flex items-center justify-center text-gray-500">
                    {item.title}
                  </div>
                )}
                <div className="absolute inset-0 bg-black/0 group-hover:bg-black/40 transition-colors" />
                <div className="absolute bottom-0 left-0 right-0 h-1 bg-gray-700">
                  <div
                    className="h-full bg-primary-500 transition-all"
                    style={{ width: `${progress}%` }}
                  />
                </div>
              </div>
              <h3 className="mt-2 font-semibold text-sm line-clamp-1 group-hover:text-primary-400 transition-colors">
                {item.title}
              </h3>
            </Link>
          )
        })}
      </div>
    </section>
  )
}

