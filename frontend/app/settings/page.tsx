'use client'

import { ReactNode, useEffect, useState, useRef } from 'react'
import { FiRefreshCw, FiServer, FiSettings } from 'react-icons/fi'
import { api } from '@/lib/api'
import { useNotifications } from '@/contexts/NotificationContext'
import LibraryWizard from '@/components/libraries/LibraryWizard'
import MetadataSettings from '@/components/settings/MetadataSettings'

const LANGUAGE_OPTIONS = [
  { code: '', label: 'Auto' },
  { code: 'eng', label: 'English' },
  { code: 'ger', label: 'German' },
  { code: 'spa', label: 'Spanish' },
  { code: 'fra', label: 'French' },
  { code: 'ita', label: 'Italian' },
  { code: 'jpn', label: 'Japanese' },
  { code: 'kor', label: 'Korean' },
]

export default function SettingsPage() {
  const { showNotification } = useNotifications()
  const [libraries, setLibraries] = useState<any[]>([])
  const [profiles, setProfiles] = useState<any[]>([])
  const [loadingLibraries, setLoadingLibraries] = useState(true)
  const [loadingProfiles, setLoadingProfiles] = useState(true)
  const [wizardOpen, setWizardOpen] = useState(false)
  const [editingLibrary, setEditingLibrary] = useState<any | null>(null)
  const fetchingLibrariesRef = useRef(false)
  const fetchingProfilesRef = useRef(false)

  const fetchLibraries = async () => {
    if (fetchingLibrariesRef.current) return
    fetchingLibrariesRef.current = true
    try {
      const { data } = await api.get('/libraries')
      setLibraries(data || [])
    } catch (error) {
      console.error('Failed to fetch libraries', error)
    } finally {
      setLoadingLibraries(false)
      fetchingLibrariesRef.current = false
    }
  }

  const fetchProfiles = async () => {
    if (fetchingProfilesRef.current) return
    fetchingProfilesRef.current = true
    try {
      const { data } = await api.get('/profiles')
      setProfiles(data || [])
    } catch (error) {
      console.error('Failed to fetch profiles', error)
    } finally {
      setLoadingProfiles(false)
      fetchingProfilesRef.current = false
    }
  }

  useEffect(() => {
    let mounted = true
    
    const loadData = async () => {
      await Promise.all([fetchLibraries(), fetchProfiles()])
    }
    
    if (mounted) {
      loadData()
    }
    
    // Listen for library changes
    const handleLibraryChange = () => {
      if (mounted) {
        fetchLibraries()
      }
    }
    
    window.addEventListener('libraryChanged', handleLibraryChange)
    return () => {
      mounted = false
      window.removeEventListener('libraryChanged', handleLibraryChange)
    }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const triggerScan = async (libraryId: string) => {
    try {
      await api.post(`/libraries/${libraryId}/scan`)
      showNotification('success', 'Scan queued successfully')
    } catch (error) {
      showNotification('error', 'Failed to queue scan')
    }
  }

  const triggerMetadataRefresh = async (libraryId: string) => {
    try {
      await api.post(`/libraries/${libraryId}/refresh-metadata`)
      showNotification('success', 'Metadata refresh queued successfully')
    } catch (error) {
      showNotification('error', 'Failed to queue metadata refresh')
    }
  }

  return (
    <div className="space-y-10">
      <header className="rounded-3xl border border-white/10 bg-white/5 p-8 backdrop-blur">
        <p className="text-xs uppercase tracking-widest text-white/50 mb-2">Control center</p>
        <h1 className="text-4xl font-bold mb-2">Server Settings</h1>
        <p className="text-white/60 max-w-2xl">
          Configure {process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'} libraries, scanners, and streaming quality from a single place.
        </p>
      </header>

      <section className="bg-white/5 border border-white/10 rounded-3xl p-6">
        <div className="flex items-center justify-between mb-6">
          <div>
            <p className="text-xs uppercase tracking-widest text-white/40">Libraries</p>
            <h2 className="text-2xl font-semibold">Media libraries</h2>
          </div>
          <button
            onClick={() => {
              setEditingLibrary(null)
              setWizardOpen(true)
            }}
            className="px-4 py-2 rounded-2xl bg-primary-500 text-black font-semibold hover:bg-primary-400 transition"
          >
            Add Library
          </button>
        </div>

        {loadingLibraries ? (
          <div className="text-white/60">Loading libraries...</div>
        ) : libraries.length === 0 ? (
          <div className="text-white/50">No libraries yet. Create one to begin scanning media.</div>
        ) : (
          <div className="space-y-4">
            {libraries.map((library) => (
              <div
                key={library.id}
                className="flex items-center justify-between bg-black/30 border border-white/5 rounded-2xl px-4 py-3"
              >
                <div>
                  <p className="font-semibold">{library.name}</p>
                  <p className="text-xs text-white/40">
                    {library.library_type.toUpperCase()} • {library.language}{' '}
                    {library.paths?.length ? `• ${library.paths.length} folder(s)` : ''}
                  </p>
                </div>
                <div className="flex items-center gap-3">
                  <button
                    onClick={() => triggerScan(library.id)}
                    className="flex items-center gap-2 text-sm px-3 py-2 rounded-xl bg-white/5 hover:bg-white/10 transition"
                    title="Scan library for new media files"
                  >
                    <FiRefreshCw /> Scan
                  </button>
                  <button
                    onClick={() => triggerMetadataRefresh(library.id)}
                    className="flex items-center gap-2 text-sm px-3 py-2 rounded-xl bg-white/5 hover:bg-white/10 transition text-primary-400 hover:text-primary-300"
                    title="Refresh metadata for all media in this library"
                  >
                    <FiRefreshCw /> Refresh Metadata
                  </button>
                  <button
                    onClick={() => {
                      setEditingLibrary(library)
                      setWizardOpen(true)
                    }}
                    className="text-sm px-3 py-2 rounded-xl bg-white/5 hover:bg-white/10 transition text-primary-400 hover:text-primary-300"
                  >
                    Edit
                  </button>
                  <button
                    onClick={async () => {
                      if (confirm(`Are you sure you want to delete "${library.name}"? This action cannot be undone.`)) {
                        try {
                          await api.delete(`/libraries/${library.id}`)
                          fetchLibraries()
                          window.dispatchEvent(new CustomEvent('libraryChanged'))
                          showNotification('success', 'Library deleted successfully')
                        } catch (error) {
                          console.error('Failed to delete library', error)
                          showNotification('error', 'Failed to delete library')
                        }
                      }
                    }}
                    className="text-sm px-3 py-2 rounded-xl bg-red-500/20 hover:bg-red-500/30 transition text-red-400 hover:text-red-300"
                  >
                    Delete
                  </button>
                  <a
                    href={`/libraries/${library.id}`}
                    className="text-primary-400 text-sm hover:text-primary-300"
                  >
                    View →
                  </a>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>

      <section className="bg-white/5 border border-white/10 rounded-3xl p-6 space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-widest text-white/40">Profiles</p>
            <h2 className="text-2xl font-semibold">Playback preferences</h2>
          </div>
        </div>
        {loadingProfiles ? (
          <div className="text-white/60">Loading profiles...</div>
        ) : profiles.length === 0 ? (
          <div className="text-white/50 text-sm">No profiles yet. Create a profile first.</div>
        ) : (
          <div className="space-y-3">
            {profiles.map((profile) => (
              <div
                key={profile.id}
                className="flex flex-col md:flex-row md:items-center md:justify-between gap-4 bg-black/30 border border-white/5 rounded-2xl px-4 py-3"
              >
                <div>
                  <p className="font-semibold">{profile.name}</p>
                  <p className="text-xs text-white/40">{profile.is_child ? 'Kid profile' : 'Full access'}</p>
                </div>
                <div className="flex flex-wrap gap-4 items-center">
                  <PreferenceSelect
                    label="Audio"
                    value={profile.preferred_audio_language || ''}
                    onChange={(value) => updateProfilePreferences(profile, { preferred_audio_language: value }, fetchProfiles)}
                  />
                  <PreferenceSelect
                    label="Subtitles"
                    value={profile.preferred_subtitle_language || ''}
                    onChange={(value) => updateProfilePreferences(profile, { preferred_subtitle_language: value }, fetchProfiles)}
                  />
                </div>
              </div>
            ))}
          </div>
        )}
      </section>

      <section className="bg-white/5 border border-white/10 rounded-3xl p-6">
        <MetadataSettings />
      </section>

      <section className="grid md:grid-cols-2 gap-6">
        <InfoCard
          icon={<FiServer className="text-primary-400" />}
          title="Transcoding & bandwidth"
          description="Tune max remote bitrates, hardware acceleration, and LAN priorities for the transcoder."
          actionLabel="Configure →"
          onAction={() => showNotification('info', 'This feature is coming soon!')}
        />
        <InfoCard
          icon={<FiSettings className="text-primary-400" />}
          title="Profiles & access"
          description="Manage viewer profiles, rating restrictions, and per-library permissions."
          actionLabel="Manage users →"
          onAction={() => showNotification('info', 'This feature is coming soon!')}
        />
      </section>

      <LibraryWizard
        open={wizardOpen}
        onClose={() => {
          setWizardOpen(false)
          setEditingLibrary(null)
        }}
        onCreated={() => {
          fetchLibraries()
          setEditingLibrary(null)
        }}
        library={editingLibrary}
      />
    </div>
  )
}

function PreferenceSelect({
  label,
  value,
  onChange,
}: {
  label: string
  value: string
  onChange: (value: string) => void
}) {
  return (
    <label className="text-xs uppercase tracking-[0.3em] text-white/40 flex items-center gap-2">
      <span>{label}</span>
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="bg-white/5 border border-white/10 rounded-xl px-3 py-2 text-sm text-white focus:outline-none focus:border-primary-400"
      >
        {LANGUAGE_OPTIONS.map((option) => (
          <option key={option.code || 'auto'} value={option.code}>
            {option.label}
          </option>
        ))}
      </select>
    </label>
  )
}

async function updateProfilePreferences(profile: any, changes: Record<string, string>, refreshCallback?: () => void) {
  try {
    await api.put(`/profiles/${profile.id}`, {
      name: profile.name,
      avatar_url: profile.avatar_url,
      is_child: profile.is_child,
      parental_rating_limit: profile.parental_rating_limit,
      preferred_audio_language: changes.preferred_audio_language ?? profile.preferred_audio_language,
      preferred_subtitle_language: changes.preferred_subtitle_language ?? profile.preferred_subtitle_language,
    })
    // Only refresh if callback provided and changes were actually made
    if (refreshCallback && Object.keys(changes).length > 0) {
      refreshCallback()
    }
  } catch (error) {
    console.error('Failed to update profile preferences', error)
  }
}

function InfoCard({
  icon,
  title,
  description,
  actionLabel,
  onAction,
}: {
  icon: ReactNode
  title: string
  description: string
  actionLabel: string
  onAction?: () => void
}) {
  return (
    <div className="bg-white/5 border border-white/10 rounded-3xl p-6">
      <div className="flex items-center gap-3 mb-4">
        {icon}
        <div>
          <p className="text-xs uppercase tracking-widest text-white/40">{process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'}</p>
          <h3 className="text-xl font-semibold">{title}</h3>
        </div>
      </div>
      <p className="text-sm text-white/60 mb-4">{description}</p>
      <button 
        onClick={onAction}
        className="text-sm text-primary-400 hover:text-primary-300"
      >
        {actionLabel}
      </button>
    </div>
  )
}

