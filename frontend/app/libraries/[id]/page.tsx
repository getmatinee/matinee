'use client'

import { useEffect, useState } from 'react'
import { useParams } from 'next/navigation'
import MediaGrid from '@/components/MediaGrid'
import { api } from '@/lib/api'

export default function LibraryDetailPage() {
  const params = useParams()
  const libraryId = Array.isArray(params?.id) ? params?.id[0] : (params?.id as string | undefined)
  const [library, setLibrary] = useState<any>(null)
  const [media, setMedia] = useState<any[]>([])
  const [series, setSeries] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const load = async () => {
      try {
        const libRes = await api.get(`/libraries/${libraryId}`)
        setLibrary(libRes.data)

        if (libRes.data?.library_type === 'tv') {
          const tvRes = await api.get(`/tv`, { params: { library_id: libraryId } })
          setSeries(tvRes.data || [])
        } else {
          const mediaRes = await api.get(`/libraries/${libraryId}/recent`)
          setMedia(mediaRes.data.media || [])
        }
      } catch (error) {
        console.error('Failed to load library', error)
      } finally {
        setLoading(false)
      }
    }
    if (libraryId) {
      load()
    }
  }, [libraryId])

  if (loading) {
    return <div className="text-white/60">Loading library...</div>
  }

  if (!library) {
    return <div className="text-white/60">Library not found</div>
  }

  return (
    <div className="space-y-8">
      <header className="rounded-3xl border border-white/10 bg-white/5 p-8 backdrop-blur">
        <p className="text-xs uppercase tracking-widest text-white/40">{library.library_type}</p>
        <h1 className="text-4xl font-bold">{library.name}</h1>
        <div className="text-white/60 text-sm mt-2">
          {library.paths?.length ? `${library.paths.length} folders` : 'No folders configured yet'}
        </div>
      </header>

      {library.library_type === 'tv' ? (
        <section>
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-2xl font-semibold">Shows</h2>
          </div>
          <MediaGrid media={series} />
        </section>
      ) : (
        <section>
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-2xl font-semibold">Recently Added</h2>
          </div>
          <MediaGrid media={media} />
        </section>
      )}
    </div>
  )
}

