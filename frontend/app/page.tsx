'use client'

import { useEffect, useState, useRef } from 'react'
import MediaGrid from '@/components/MediaGrid'
import { api } from '@/lib/api'

interface Library {
  id: string
  name: string
  library_type: string
}

export default function Home() {
  const [libraries, setLibraries] = useState<Library[]>([])
  const [libraryMedia, setLibraryMedia] = useState<Record<string, any[]>>({})
  const [loading, setLoading] = useState(true)
  const fetchingRef = useRef(false)

  useEffect(() => {
    if (fetchingRef.current) return
    fetchingRef.current = true

    let cancelled = false

    const fetchLibrariesAndMedia = async () => {
      try {
        const { data } = await api.get('/libraries')
        if (cancelled) {
          fetchingRef.current = false
          return
        }
        setLibraries(data || [])

        const mediaEntries: Record<string, any[]> = {}
        await Promise.all(
          (data || []).map(async (library: Library) => {
            if (cancelled) return
            try {
              const res = await api.get(`/libraries/${library.id}/recent`)
              if (!cancelled) {
                mediaEntries[library.id] = res.data.media || []
              }
            } catch (err) {
              if (!cancelled) {
                console.error('Failed to fetch library media', err)
              }
            }
          }),
        )
        if (!cancelled) {
          setLibraryMedia(mediaEntries)
        }

      } catch (error) {
        if (!cancelled) {
          console.error('Failed to fetch libraries:', error)
        }
      } finally {
        if (!cancelled) {
          setLoading(false)
          fetchingRef.current = false
        }
      }
    }
    fetchLibrariesAndMedia()
    
    return () => {
      cancelled = true
      fetchingRef.current = false
    }
  }, [])

  return (
    <div className="space-y-12">
      <Hero />
      {loading && (
        <div className="text-center py-10 text-white/50">Loading your libraries...</div>
      )}

      {!loading && libraries.length === 0 && (
        <div className="bg-white/5 border border-white/10 rounded-3xl p-10 text-center">
          <h2 className="text-2xl font-semibold mb-2">Add your first library</h2>
          <p className="text-white/60">Head over to Settings → Libraries to get started.</p>
        </div>
      )}

      {libraries.map((library) => (
        <section key={library.id} className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-xs uppercase tracking-widest text-white/40">{library.library_type}</p>
              <h2 className="text-2xl font-semibold">{library.name}</h2>
            </div>
            <a
              href={`/libraries/${library.id}`}
              className="text-sm text-primary-400 hover:text-primary-300 transition"
            >
              View all →
            </a>
          </div>
          <MediaGrid media={libraryMedia[library.id] || []} />
        </section>
      ))}
      
    </div>
  )
}

function Hero() {
  return (
    <section className="rounded-3xl bg-gradient-to-r from-primary-900/60 via-primary-600/40 to-transparent border border-white/10 p-8 backdrop-blur">
      <p className="text-sm uppercase tracking-widest text-white/70 mb-2">Your private cinema</p>
      <h1 className="text-4xl md:text-5xl font-semibold mb-4">
        Welcome to <span className="text-primary-300">{process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'}</span>
      </h1>
      <p className="text-white/70 max-w-3xl">
        Organize movies, shows, music, and more with a premium UI, powerful library controls, and future-ready
        streaming.
      </p>
    </section>
  )
}

