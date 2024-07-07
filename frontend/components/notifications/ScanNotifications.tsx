'use client'

import { useEffect, useState } from 'react'
import { FiBell } from 'react-icons/fi'
import { api } from '@/lib/api'

interface Job {
  id: string
  library_id: string
  job_type: string
  status: string
  created_at: string
  updated_at: string
  started_at?: string
  completed_at?: string
}

export default function ScanNotifications() {
  const [jobs, setJobs] = useState<Job[]>([])
  const [open, setOpen] = useState(false)

  useEffect(() => {
    fetchJobs()
    const interval = setInterval(fetchJobs, 5000)
    return () => clearInterval(interval)
  }, [])

  const fetchJobs = async () => {
    try {
      const { data } = await api.get('/jobs', { params: { limit: 8 } })
      setJobs(data.jobs || [])
    } catch (error) {
      console.error('Failed to load jobs feed', error)
    }
  }

  const activeJobs = jobs.filter((job) => job.status === 'running' || job.status === 'pending')

  return (
    <div className="relative">
      <button
        onClick={() => setOpen((prev) => !prev)}
        className="p-3 rounded-2xl bg-white/5 hover:bg-white/10 transition text-white/80 relative"
      >
        <FiBell />
        {activeJobs.length > 0 && (
          <span className="absolute -top-1 -right-1 w-3 h-3 rounded-full bg-primary-500 animate-pulse" />
        )}
      </button>
      {open && (
        <div className="absolute right-0 mt-2 w-80 rounded-2xl border border-white/10 bg-[#080d18] shadow-2xl z-50 overflow-hidden">
          <div className="px-4 py-3 border-b border-white/10 flex items-center justify-between">
            <p className="text-sm font-semibold text-white">Library Activity</p>
            <button
              onClick={fetchJobs}
              className="text-xs text-white/50 hover:text-white transition"
            >
              Refresh
            </button>
          </div>
          <div className="max-h-80 overflow-y-auto divide-y divide-white/5">
            {jobs.length === 0 && <p className="text-xs text-white/40 px-4 py-6">No recent jobs</p>}
            {jobs.map((job) => (
              <div key={job.id} className="px-4 py-3 text-sm text-white/80">
                <div className="flex items-center justify-between">
                  <span className="font-semibold capitalize">{job.job_type}</span>
                  <StatusBadge status={job.status} />
                </div>
                <p className="text-xs text-white/50 mt-1">
                  Started {new Date(job.created_at).toLocaleTimeString()}
                </p>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

function StatusBadge({ status }: { status: string }) {
  const color =
    status === 'completed'
      ? 'bg-emerald-500/20 text-emerald-300'
      : status === 'running'
      ? 'bg-primary-500/20 text-primary-300 animate-pulse'
      : status === 'failed'
      ? 'bg-red-500/20 text-red-300'
      : 'bg-white/10 text-white/70'
  return (
    <span className={`px-2 py-0.5 rounded-full text-xs uppercase tracking-wide ${color}`}>
      {status}
    </span>
  )
}

