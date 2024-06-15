'use client'

import { useEffect, useMemo, useState } from 'react'
import { api } from '@/lib/api'
import { useNotifications } from '@/contexts/NotificationContext'

const libraryTypes = [
  { id: 'movie', label: 'Movies' },
  { id: 'tv', label: 'TV Shows' },
  { id: 'music', label: 'Music' },
  { id: 'photos', label: 'Photos' },
  { id: 'other', label: 'Other Videos' },
]

const pinnedLanguageOptions = [
  { code: 'en-US', label: 'English (United States)' },
  { code: 'de-DE', label: 'German (Germany)' },
  { code: 'it-IT', label: 'Italian (Italy)' },
  { code: 'es-ES', label: 'Spanish (Spain)' },
  { code: 'fr-FR', label: 'French (France)' },
]

const additionalLanguageCodes = [
  'ar', 'bg', 'cs', 'da', 'el', 'en-GB', 'en-CA', 'es-MX', 'et', 'fi', 'he', 'hi',
  'hr', 'hu', 'id', 'ja', 'ko', 'lt', 'lv', 'nb', 'nl', 'pl', 'pt-BR', 'pt-PT',
  'ro', 'ru', 'sk', 'sl', 'sv', 'th', 'tr', 'uk', 'vi', 'zh-CN', 'zh-TW',
]

const languageDisplay = typeof Intl !== 'undefined' && typeof Intl.DisplayNames !== 'undefined'
  ? new Intl.DisplayNames(['en'], { type: 'language' })
  : null

const getLanguageLabel = (code: string) => {
  try {
    return languageDisplay?.of(code) ?? code
  } catch {
    return code
  }
}

interface LibraryWizardProps {
  open: boolean
  onClose: () => void
  onCreated: () => void
  library?: any // Library to edit, if provided
}

export default function LibraryWizard({ open, onClose, onCreated, library }: LibraryWizardProps) {
  const { showNotification } = useNotifications()
  const [step, setStep] = useState(0)
  const [loading, setLoading] = useState(false)
  const [form, setForm] = useState({
    library_type: 'movie',
    name: '',
    language: 'en-US',
    paths: [''],
  })
  const [pickerIndex, setPickerIndex] = useState<number | null>(null)
  const [pickerInitialPath, setPickerInitialPath] = useState<string>('')

  // Load library data when editing
  useEffect(() => {
    if (library && open) {
      // Extract path strings from LibraryPath objects if needed
      const pathStrings = library.paths
        ? library.paths.map((p: any) => (typeof p === 'string' ? p : p.path || '')).filter((p: string) => p)
        : ['']
      if (pathStrings.length === 0) pathStrings.push('')
      
      setForm({
        library_type: library.library_type || 'movie',
        name: library.name || '',
        language: library.language || 'en-US',
        paths: pathStrings,
      })
      setStep(0)
    } else if (!library && open) {
      // Reset form for new library
      setForm({ library_type: 'movie', name: '', language: 'en-US', paths: [''] })
      setStep(0)
    }
  }, [library, open])

  const otherLanguageOptions = useMemo(() => {
    return additionalLanguageCodes
      .filter((code) => !pinnedLanguageOptions.some((pinned) => pinned.code === code))
      .map((code) => ({
        code,
        label: getLanguageLabel(code),
      }))
      .sort((a, b) => a.label.localeCompare(b.label))
  }, [])

  const nextStep = () => setStep((prev) => Math.min(prev + 1, 2))
  const prevStep = () => setStep((prev) => Math.max(prev - 1, 0))

  const handlePathChange = (value: string, index: number) => {
    setForm((prev) => {
      const updated = [...prev.paths]
      updated[index] = value
      return { ...prev, paths: updated }
    })
  }

  const addPath = () => setForm((prev) => ({ ...prev, paths: [...prev.paths, ''] }))

  const removePath = (index: number) =>
    setForm((prev) => ({ ...prev, paths: prev.paths.filter((_, i) => i !== index) }))

  const openPicker = (index: number) => {
    setPickerIndex(index)
    setPickerInitialPath(form.paths[index] || '/')
  }

  const handleSelectFolder = (path: string) => {
    if (pickerIndex === null) return
    const normalized = path === '/' ? '/' : path
    handlePathChange(normalized, pickerIndex)
    setPickerIndex(null)
  }

  const handleSubmit = async () => {
    setLoading(true)
    try {
      const payload = {
        ...form,
        paths: form.paths.filter((path) => path.trim().length > 0),
      }
      let libraryId: string
      if (library) {
        await api.patch(`/libraries/${library.id}`, payload)
        libraryId = library.id
        showNotification('success', 'Library updated successfully')
      } else {
        const response = await api.post('/libraries', payload)
        libraryId = response.data.id
        showNotification('success', 'Library created successfully')
        
        // Trigger automatic first scan
        try {
          await api.post(`/libraries/${libraryId}/scan`)
          showNotification('info', 'Initial library scan started')
        } catch (scanError) {
          console.error('Failed to start scan', scanError)
          showNotification('warning', 'Library created but scan could not be started automatically')
        }
      }
      
      // Trigger library refresh
      window.dispatchEvent(new CustomEvent('libraryChanged'))
      onCreated()
      onClose()
      setStep(0)
      setForm({ library_type: 'movie', name: '', language: 'en-US', paths: [''] })
    } catch (error: any) {
      showNotification('error', error.response?.data?.error || `Failed to ${library ? 'update' : 'create'} library`)
    } finally {
      setLoading(false)
    }
  }

  if (!open) return null

  return (
    <div className="fixed inset-0 backdrop-blur flex items-center justify-center z-50" style={{ marginTop: 0 }}>
      <div className="bg-[#0b0f1a] border border-white/10 rounded-3xl w-full max-w-2xl p-8 space-y-6">
        <h2 className="text-2xl font-semibold">{library ? 'Edit Library' : 'Add Library'}</h2>
        <div className="flex items-center gap-3 text-xs uppercase tracking-widest text-white/40">
          {['Choose Type', 'Name & Language', 'Content Folders'].map((label, index) => (
            <div key={label} className="flex items-center gap-2">
              <span
                className={`w-8 h-8 rounded-full flex items-center justify-center ${
                  step >= index ? 'bg-primary-500 text-black' : 'bg-white/10'
                }`}
              >
                {index + 1}
              </span>
              <span>{label}</span>
            </div>
          ))}
        </div>

        {step === 0 && (
          <div className="grid grid-cols-2 gap-4">
            {libraryTypes.map((type) => (
              <button
                key={type.id}
                onClick={() => setForm((prev) => ({ ...prev, library_type: type.id }))}
                className={`p-4 rounded-2xl border ${
                  form.library_type === type.id ? 'border-primary-400 bg-primary-500/10' : 'border-white/10'
                }`}
              >
                <p className="font-semibold">{type.label}</p>
                <p className="text-xs text-white/40 mt-1">
                  {type.id === 'movie'
                    ? 'Ideal for films and documentaries'
                    : type.id === 'tv'
                    ? 'Organize episodic content'
                    : 'Customizable library'}
                </p>
              </button>
            ))}
          </div>
        )}

        {step === 1 && (
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium mb-2">Library name</label>
              <input
                type="text"
                value={form.name}
                onChange={(e) => setForm((prev) => ({ ...prev, name: e.target.value }))}
                placeholder="e.g. Movies 4K"
                className="w-full bg-white/5 border border-white/10 rounded-2xl px-4 py-3 outline-none focus:border-primary-400"
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-2">Language</label>
              <select
                value={form.language}
                onChange={(e) => setForm((prev) => ({ ...prev, language: e.target.value }))}
                className="w-full bg-white/5 border border-white/10 rounded-2xl px-4 py-3 outline-none focus:border-primary-400"
              >
                <optgroup label="Pinned languages">
                  {pinnedLanguageOptions.map((lang) => (
                    <option key={lang.code} value={lang.code}>
                      {lang.label}
                    </option>
                  ))}
                </optgroup>
                <optgroup label="All languages">
                  {otherLanguageOptions.map((lang) => (
                    <option key={lang.code} value={lang.code}>
                      {lang.label}
                    </option>
                  ))}
                </optgroup>
              </select>
            </div>
          </div>
        )}

        {step === 2 && (
          <div className="space-y-4">
            {form.paths.map((path, index) => (
              <div key={index} className="flex gap-3 items-center">
                <input
                  type="text"
                  value={path}
                  onChange={(e) => handlePathChange(e.target.value, index)}
                  placeholder="/mnt/media/movies"
                  className="flex-1 bg-white/5 border border-white/10 rounded-2xl px-4 py-3 outline-none focus:border-primary-400"
                />
                <button
                  type="button"
                  onClick={() => openPicker(index)}
                  className="px-3 py-2 rounded-xl text-sm bg-white/5 border border-white/10 hover:bg-white/10 transition"
                >
                  Browse
                </button>
                {form.paths.length > 1 && (
                  <button
                    onClick={() => removePath(index)}
                    className="text-white/50 hover:text-red-300 transition text-sm"
                  >
                    Remove
                  </button>
                )}
              </div>
            ))}
            <button onClick={addPath} className="text-primary-400 text-sm hover:text-primary-300">
              + Add folder
            </button>
          </div>
        )}

        <div className="flex justify-between pt-4 border-t border-white/10">
          <button
            onClick={step === 0 ? onClose : prevStep}
            className="px-4 py-2 rounded-xl text-sm bg-white/5 hover:bg-white/10 transition"
          >
            {step === 0 ? 'Cancel' : 'Back'}
          </button>
          {step < 2 ? (
            <button
              onClick={nextStep}
              disabled={step === 1 && !form.name.trim()}
              className="px-6 py-2 rounded-xl bg-primary-500 text-black font-semibold disabled:opacity-40"
            >
              Continue
            </button>
          ) : (
            <button
              onClick={handleSubmit}
              disabled={loading}
              className="px-6 py-2 rounded-xl bg-primary-500 text-black font-semibold disabled:opacity-40"
            >
              {loading ? (library ? 'Updating...' : 'Creating...') : library ? 'Update Library' : 'Add Library'}
            </button>
          )}
        </div>
      </div>
      <DirectoryPickerModal
        open={pickerIndex !== null}
        initialPath={pickerInitialPath}
        onClose={() => setPickerIndex(null)}
        onSelect={handleSelectFolder}
      />
    </div>
  )
}

interface DirectoryPickerModalProps {
  open: boolean
  initialPath: string
  onClose: () => void
  onSelect: (path: string) => void
}

interface DirectoryEntry {
  name: string
  path: string
  is_dir: boolean
}

function DirectoryPickerModal({ open, initialPath, onClose, onSelect }: DirectoryPickerModalProps) {
  const [requestedPath, setRequestedPath] = useState('/')
  const [displayPath, setDisplayPath] = useState('/')
  const [basePath, setBasePath] = useState('')
  const [entries, setEntries] = useState<DirectoryEntry[]>([])
  const [parentPath, setParentPath] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [warnings, setWarnings] = useState<string[]>([])

  useEffect(() => {
    if (open) {
      setRequestedPath(initialPath || '/')
    }
  }, [open, initialPath])

  useEffect(() => {
    if (!open) return
    const fetchDirectories = async () => {
      setLoading(true)
      setError(null)
      setWarnings([])
      try {
        const { data } = await api.get('/libraries/browse', {
          params: { path: requestedPath },
        })
        setEntries(data.entries || [])
        setParentPath(data.parent_path ?? null)
        setBasePath(data.base_path || '')
        setDisplayPath(data.current_path || requestedPath)
        setWarnings(Array.isArray(data.warnings) ? data.warnings : [])
      } catch (err) {
        console.error(err)
        const serverMessage =
          (err as any)?.response?.data?.error || (err as any)?.message || 'Failed to load directories'
        setError(`Failed to load directories: ${serverMessage}`)
      } finally {
        setLoading(false)
      }
    }
    fetchDirectories()
  }, [open, requestedPath])

  const absolutePath = useMemo(() => {
    if (!basePath) return displayPath
    const normalizedBase = basePath.endsWith('/') ? basePath.slice(0, -1) : basePath
    if (displayPath === '/' || displayPath === '') {
      return normalizedBase || '/'
    }
    return `${normalizedBase}${displayPath}`
  }, [basePath, displayPath])

  if (!open) return null

  return (
    <div className="fixed inset-0 bg-black/70 backdrop-blur flex items-center justify-center z-50">
      <div className="bg-[#050912] border border-white/10 rounded-3xl w-full max-w-3xl p-6 space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-widest text-white/40">Media path</p>
            <p className="font-mono text-sm text-primary-300">{absolutePath}</p>
          </div>
          <button onClick={onClose} className="text-white/60 hover:text-white text-sm">
            Close
          </button>
        </div>

        {parentPath && (
          <button
            onClick={() => setRequestedPath(parentPath)}
            className="text-sm text-primary-400 hover:text-primary-300"
          >
            ← Back to {parentPath}
          </button>
        )}

        {warnings.length > 0 && (
          <div className="text-xs text-amber-300 border border-amber-500/30 bg-amber-500/5 rounded-2xl px-4 py-3">
            {warnings.map((warning) => (
              <p key={warning}>{warning}</p>
            ))}
          </div>
        )}

        <div className="border border-white/10 rounded-2xl max-h-80 overflow-y-auto">
          {loading ? (
            <div className="p-6 text-white/60">Loading directories...</div>
          ) : error ? (
            <div className="p-6 text-red-300 text-sm">{error}</div>
          ) : entries.length === 0 ? (
            <div className="p-6 text-white/50 text-sm">No subdirectories in this path.</div>
          ) : (
            <ul className="divide-y divide-white/5">
              {entries.map((entry) => (
                <li key={entry.path}>
                  <button
                    onClick={() => setRequestedPath(entry.path)}
                    className="w-full flex items-center justify-between px-4 py-3 text-left hover:bg-white/5 transition"
                  >
                    <span>{entry.name}</span>
                    <span className="text-xs text-white/40">Open</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>

        <div className="flex justify-between">
          <div className="text-xs text-white/40">
            Only directories under the configured MEDIA_PATH are shown.
          </div>
          <button
            onClick={() => {
              onSelect(absolutePath)
              onClose()
            }}
            className="px-4 py-2 rounded-xl bg-primary-500 text-black font-semibold"
          >
            Use this folder
          </button>
        </div>
      </div>
    </div>
  )
}

