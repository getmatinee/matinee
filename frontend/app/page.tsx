'use client'

import { useEffect, useState, useRef } from 'react'
import ContinueWatching from '@/components/ContinueWatching'
import MediaGrid from '@/components/MediaGrid'
import VideoPlayerModal from '@/components/player/VideoPlayerModal'
import { api } from '@/lib/api'

interface Library {
  id: string
  name: string
  library_type: string
}

export default function Home() {
  const [libraries, setLibraries] = useState<Library[]>([])
  const [libraryMedia, setLibraryMedia] = useState<Record<string, any[]>>({})
  const [recentPlayback, setRecentPlayback] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [playerOpen, setPlayerOpen] = useState(false)
  const [playerMedia, setPlayerMedia] = useState<{
    mediaFileId: string
    title: string
    audioTracks: any[]
    subtitleTracks: any[]
    startTime?: number
  } | null>(null)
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

        // Fetch recently played content
        try {
          const { data: recentData } = await api.get('/playback/recent?limit=20')
          if (!cancelled) {
            setRecentPlayback(recentData || [])
          }
        } catch (err) {
          if (!cancelled) {
            console.error('Failed to fetch recent playback', err)
          }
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
      {recentPlayback.length > 0 && (
        <section className="space-y-4">
          <h2 className="text-2xl font-semibold">Recently Played</h2>
          <MediaGrid 
            media={recentPlayback.map((item) => ({
              id: item.media_id,
              title: item.title,
              poster_url: item.poster_url,
              media_type: item.media_type,
              playback_state: {
                current_time_seconds: item.current_time_seconds,
                watched: item.watched,
              },
            }))}
            onPlay={async (item) => {
              try {
                // Recent playback already includes media_file_id
                const recentItem = recentPlayback.find(r => r.media_id === item.id)
                let mediaFileId: string | undefined
                let audioTracks: any[] = []
                let subtitleTracks: any[] = []
                
                if (recentItem?.media_file_id) {
                  mediaFileId = recentItem.media_file_id
                  // Get tracks for this file
                  try {
                    const tracksRes = await api.get(`/media-files/${mediaFileId}/tracks`)
                    audioTracks = tracksRes.data.audio_tracks || []
                    subtitleTracks = tracksRes.data.subtitle_tracks || []
                  } catch (e) {
                    console.log('Could not fetch tracks, will use defaults')
                  }
                } else {
                  // Fallback: get media details
                  const mediaType = item.media_type === 'tv_series' ? 'tv' : item.media_type === 'movie' ? 'movies' : 'documentaries'
                  const mediaRes = await api.get(`/${mediaType}/${item.id}`)
                  const media = mediaRes.data
                  
                  if (media.files && media.files.length > 0) {
                    mediaFileId = media.files[0].id
                    // Get tracks for this file
                    if (mediaFileId) {
                      try {
                        const tracksRes = await api.get(`/media-files/${mediaFileId}/tracks`)
                        audioTracks = tracksRes.data.audio_tracks || []
                        subtitleTracks = tracksRes.data.subtitle_tracks || []
                      } catch (e) {
                        console.log('Could not fetch tracks, will use defaults')
                      }
                    }
                  }
                }
                
                if (mediaFileId) {
                  setPlayerMedia({
                    mediaFileId,
                    title: item.title,
                    audioTracks,
                    subtitleTracks,
                    startTime: item.playback_state?.current_time_seconds,
                  })
                  setPlayerOpen(true)
                }
              } catch (error) {
                console.error('Failed to open player', error)
              }
            }}
          />
        </section>
      )}
      <ContinueWatching />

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
      
      <VideoPlayerModal
        open={playerOpen && playerMedia !== null}
        onClose={() => {
          setPlayerOpen(false)
          setPlayerMedia(null)
        }}
        title={playerMedia?.title || ''}
        mediaFileId={playerMedia?.mediaFileId}
        audioTracks={playerMedia?.audioTracks || []}
        subtitleTracks={playerMedia?.subtitleTracks || []}
        startTime={playerMedia?.startTime}
      />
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

