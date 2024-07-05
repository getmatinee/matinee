'use client'

import { useEffect, useState } from 'react'
import MediaGrid from '@/components/MediaGrid'
import { api } from '@/lib/api'

export default function DocumentariesPage() {
  const [documentaries, setDocumentaries] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchDocumentaries()
  }, [])

  const fetchDocumentaries = async () => {
    try {
      setLoading(true)
      const response = await api.get('/documentaries')
      setDocumentaries(response.data.media || [])
    } catch (error) {
      console.error('Failed to fetch documentaries:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="p-8">
      <h1 className="text-4xl font-bold mb-8">Documentaries</h1>
      {loading ? (
        <div className="text-center py-12">Loading...</div>
      ) : (
        <MediaGrid media={documentaries} />
      )}
    </div>
  )
}
