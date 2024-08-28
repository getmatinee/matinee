'use client'

import { useEffect, useState } from 'react'
import MediaGrid from '@/components/MediaGrid'
import { api } from '@/lib/api'

export default function TVPage() {
  const [series, setSeries] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchSeries()
  }, [])

  const fetchSeries = async () => {
    try {
      setLoading(true)
      const response = await api.get('/tv')
      setSeries(response.data || [])
    } catch (error) {
      console.error('Failed to fetch TV series:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="p-8">
      <h1 className="text-4xl font-bold mb-8">TV Shows</h1>
      {loading ? (
        <div className="text-center py-12">Loading...</div>
      ) : (
        <MediaGrid media={series} />
      )}
    </div>
  )
}


