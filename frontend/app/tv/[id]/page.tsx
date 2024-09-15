'use client'

import { useEffect, useState } from 'react'
import { useParams } from 'next/navigation'
import Image from 'next/image'
import { api, API_BASE_URL } from '@/lib/api'
import VideoPlayerModal from '@/components/player/VideoPlayerModal'

function resolveAsset(path?: string | null) {
  if (!path) return undefined
  if (path.startsWith('http')) return path
  return `${API_BASE_URL}${path}`
}

export default function SeriesDetailPage() {
  const params = useParams()
  const seriesId = Array.isArray(params?.id) ? params?.id[0] : (params?.id as string | undefined)
  const [series, setSeries] = useState<any | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [expandedSeason, setExpandedSeason] = useState<string | null>(null)
  const [playerEpisode, setPlayerEpisode] = useState<any | null>(null)
  const [playerOpen, setPlayerOpen] = useState(false)
  const [preferredAudio, setPreferredAudio] = useState<string | null>(null)
  const [preferredSubtitle, setPreferredSubtitle] = useState<string | null>(null)

  useEffect(() => {
    const fetchSeries = async () => {
      if (!seriesId) return
      try {
        setLoading(true)
        const response = await api.get(`/tv/${seriesId}`)
        setSeries(response.data)
        if (response.data?.seasons?.length) {
          setExpandedSeason(response.data.seasons[0].season_number?.toString())
        }
      } catch (err) {
        console.error(err)
        setError('Failed to load series details')
      } finally {
        setLoading(false)
      }
    }
    fetchSeries()
  }, [seriesId])

  useEffect(() => {
    const loadPreferences = async () => {
      try {
        const { data } = await api.get('/profiles')
        const profile = Array.isArray(data) ? data[0] : null
        if (profile) {
          setPreferredAudio(profile.preferred_audio_language || null)
          setPreferredSubtitle(profile.preferred_subtitle_language || null)
        }
      } catch (err) {
        console.error('Failed to load profile preferences', err)
      }
    }
    loadPreferences()
  }, [])

  if (loading) {
    return <div className="p-8 text-white/60">Loading series...</div>
  }

  if (error || !series) {
    return <div className="p-8 text-red-300">{error || 'Series not found'}</div>
  }

  const heroBackground = resolveAsset(series.backdrop_url || series.poster_url)

  return (
    <div className="space-y-8">
      <section className="rounded-3xl border border-white/10 overflow-hidden">
        <div
          className="relative h-80 md:h-[420px] flex items-end"
          style={{
            backgroundImage: heroBackground ? `url(${heroBackground})` : undefined,
            backgroundSize: 'cover',
            backgroundPosition: 'center',
          }}
        >
          <div className="absolute inset-0 bg-gradient-to-t from-black via-black/60 to-transparent" />
          <div className="relative p-8 md:p-12 flex gap-8 items-end">
            {series.poster_url && (
              <div className="hidden md:block w-48 h-72 relative rounded-2xl overflow-hidden border border-white/20 shadow-xl">
                <Image
                  src={resolveAsset(series.poster_url) || '/placeholder.png'}
                  alt={series.title}
                  fill
                  sizes="(max-width: 768px) 50vw, 200px"
                  className="object-cover"
                  unoptimized
                />
              </div>
            )}
            <div className="max-w-3xl space-y-4">
              <p className="text-xs uppercase tracking-[0.4em] text-white/60">
                TV SERIES
              </p>
              <h1 className="text-4xl md:text-5xl font-bold">{series.title}</h1>
              {series.overview && <p className="text-white/80 text-lg">{series.overview}</p>}
              <div className="flex gap-4 text-white/60 text-sm">
                {series.series?.total_seasons && (
                  <span>{series.series.total_seasons} Seasons</span>
                )}
                {series.series?.total_episodes && (
                  <span>{series.series.total_episodes} Episodes</span>
                )}
              </div>
            </div>
          </div>
        </div>
      </section>

      <section className="space-y-6">
        {series.seasons?.map((season: any) => {
          const seasonKey = season.season_number?.toString()
          const isExpanded = expandedSeason === seasonKey
          return (
            <div key={season.id} className="border border-white/10 rounded-3xl bg-white/5">
              <button
                className="w-full flex items-center justify-between p-6"
                onClick={() => setExpandedSeason(isExpanded ? null : seasonKey)}
              >
                <div>
                  <p className="text-xs uppercase tracking-[0.4em] text-white/60">
                    Season {season.season_number}
                  </p>
                  <h2 className="text-2xl font-semibold">{season.title || `Season ${season.season_number}`}</h2>
                  {season.overview && (
                    <p className="text-sm text-white/60 mt-2 line-clamp-2">{season.overview}</p>
                  )}
                </div>
                <span className="text-white/60">{isExpanded ? '−' : '+'}</span>
              </button>
              {isExpanded && (
                <div className="border-t border-white/10">
                  {season.episodes?.length ? (
                    <ul className="divide-y divide-white/5">
                      {season.episodes.map((episode: any) => (
                        <li
                          key={episode.id}
                          className="flex flex-col md:flex-row gap-4 p-4 md:p-6 hover:bg-white/5 transition"
                        >
                          <div className="flex-1">
                            <div className="flex items-center gap-3">
                              <span className="text-white/60 text-sm">
                                E{String(episode.episode_number).padStart(2, '0')}
                              </span>
                              <h3 className="font-semibold text-lg">{episode.title}</h3>
                            </div>
                            {episode.overview && (
                              <p className="text-sm text-white/60 mt-2">{episode.overview}</p>
                            )}
                          </div>
                          <div className="flex items-center gap-3">
                            <button
                              onClick={() => {
                                setPlayerEpisode(episode)
                                setPlayerOpen(true)
                              }}
                              className="px-4 py-2 rounded-2xl bg-primary-500 text-black font-semibold"
                            >
                              Play
                            </button>
                          </div>
                        </li>
                      ))}
                    </ul>
                  ) : (
                    <div className="p-6 text-white/60 text-sm">No episodes indexed yet.</div>
                  )}
                </div>
              )}
            </div>
          )
        })}
      </section>

      <VideoPlayerModal
        open={playerOpen && Boolean(playerEpisode?.media_file_id)}
        onClose={() => {
          setPlayerOpen(false)
          setPlayerEpisode(null)
        }}
        title={playerEpisode?.title || series?.title || 'Playback'}
        mediaFileId={playerEpisode?.media_file_id ?? undefined}
        audioTracks={playerEpisode?.audio_tracks || []}
        subtitleTracks={playerEpisode?.subtitle_tracks || []}
        preferredAudio={preferredAudio}
        preferredSubtitle={preferredSubtitle}
      />
    </div>
  )
}

