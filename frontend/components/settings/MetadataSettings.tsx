'use client'

import { useEffect, useState } from 'react'
import { FiSave, FiKey, FiImage, FiDatabase, FiCheckCircle, FiXCircle } from 'react-icons/fi'
import { api } from '@/lib/api'
import { useNotifications } from '@/contexts/NotificationContext'

interface MetadataSettings {
  provider_priority: string[]
  store_mode: string
  cache_path: string
  prefer_local: boolean
  write_nfo: boolean
  write_images: boolean
  save_to_library: boolean
  rating_provider: string
  providers: {
    tmdb_api_key?: string
    tvdb_api_key?: string
    tvdb_pin?: string
    imdb_api_key?: string
  }
}

export default function MetadataSettings() {
  const { showNotification } = useNotifications()
  const [settings, setSettings] = useState<MetadataSettings | null>(null)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [showKeys, setShowKeys] = useState(false)
  const [testingTMDB, setTestingTMDB] = useState(false)
  const [testingTVDB, setTestingTVDB] = useState(false)
  const [tmdbTestResult, setTmdbTestResult] = useState<{ valid: boolean; message?: string } | null>(null)
  const [tvdbTestResult, setTvdbTestResult] = useState<{ valid: boolean; message?: string } | null>(null)

  useEffect(() => {
    fetchSettings()
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const fetchSettings = async () => {
    try {
      const { data } = await api.get('/settings/metadata')
      setSettings(data)
    } catch (error) {
      console.error('Failed to fetch metadata settings', error)
    } finally {
      setLoading(false)
    }
  }

  const isMasked = (value: string | undefined) => {
    return value && value.startsWith('***') && value.length > 3
  }

  const saveSettings = async () => {
    if (!settings) return
    setSaving(true)
    try {
      const payload: Partial<MetadataSettings> = { ...settings }
      const providers: Partial<typeof settings.providers> = { ...settings.providers }
      
      if (isMasked(providers.tmdb_api_key)) {
        providers.tmdb_api_key = undefined
      }
      if (isMasked(providers.tvdb_api_key)) {
        providers.tvdb_api_key = undefined
      }
      if (isMasked(providers.tvdb_pin)) {
        providers.tvdb_pin = undefined
      }
      if (isMasked(providers.imdb_api_key)) {
        providers.imdb_api_key = undefined
      }
      
      payload.providers = providers as typeof settings.providers
      await api.put('/settings/metadata', payload)
      await fetchSettings()
      showNotification('success', 'Metadata settings saved successfully')
      // Clear test results after saving
      setTmdbTestResult(null)
      setTvdbTestResult(null)
    } catch (error) {
      console.error('Failed to save metadata settings', error)
      showNotification('error', 'Failed to save metadata settings')
    } finally {
      setSaving(false)
    }
  }

  const testTMDBKey = async () => {
    const apiKey = settings?.providers.tmdb_api_key
    if (!apiKey || apiKey === '' || isMasked(apiKey)) {
      showNotification('error', 'Please enter a TMDB API key first')
      return
    }
    setTestingTMDB(true)
    setTmdbTestResult(null)
    try {
      const { data } = await api.post('/settings/metadata/test/tmdb', {
        api_key: apiKey,
      })
      setTmdbTestResult(data)
      if (data.valid) {
        showNotification('success', 'TMDB API key is valid!')
      } else {
        showNotification('error', data.error || 'TMDB API key test failed')
      }
    } catch (error: any) {
      // Handle network errors or 400 Bad Request (malformed request)
      const errorMsg = error.response?.data?.error || 'Failed to test TMDB API key'
      setTmdbTestResult({ valid: false, message: errorMsg })
      showNotification('error', errorMsg)
    } finally {
      setTestingTMDB(false)
    }
  }

  const testTVDBKey = async () => {
    if (!settings?.providers.tvdb_api_key || isMasked(settings.providers.tvdb_api_key)) {
      showNotification('error', 'Please enter a TVDB API key first')
      return
    }
    setTestingTVDB(true)
    setTvdbTestResult(null)
    try {
      const { data } = await api.post('/settings/metadata/test/tvdb', {
        api_key: settings.providers.tvdb_api_key,
        pin: settings.providers.tvdb_pin || '',
      })
      setTvdbTestResult(data)
      if (data.valid) {
        showNotification('success', 'TVDB API key is valid!')
      } else {
        showNotification('error', data.error || 'TVDB API key test failed')
      }
    } catch (error: any) {
      const errorMsg = error.response?.data?.error || 'Failed to test TVDB API key'
      setTvdbTestResult({ valid: false, message: errorMsg })
      showNotification('error', errorMsg)
    } finally {
      setTestingTVDB(false)
    }
  }

  if (loading) {
    return <div className="text-white/60">Loading metadata settings...</div>
  }

  if (!settings) {
    return <div className="text-white/60">Failed to load metadata settings</div>
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-xl font-semibold mb-1">Metadata Providers</h3>
          <p className="text-sm text-white/60">
            Configure API keys and provider priority for fetching metadata
          </p>
        </div>
        <button
          onClick={saveSettings}
          disabled={saving}
          className="px-4 py-2 rounded-xl bg-primary-500 text-black font-semibold hover:bg-primary-400 transition disabled:opacity-50 flex items-center gap-2"
        >
          <FiSave className="w-4 h-4" />
          {saving ? 'Saving...' : 'Save Settings'}
        </button>
      </div>

      <div className="grid md:grid-cols-2 gap-6">
        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium mb-2">TMDB API Key</label>
            <div className="relative">
              <input
                type={showKeys ? 'text' : 'password'}
                value={isMasked(settings.providers.tmdb_api_key) ? '' : (settings.providers.tmdb_api_key || '')}
                onChange={(e) =>
                  setSettings({
                    ...settings,
                    providers: { ...settings.providers, tmdb_api_key: e.target.value },
                  })
                }
                placeholder={isMasked(settings.providers.tmdb_api_key) ? 'API key is set (enter new value to change)' : 'Enter TMDB API key'}
                className="w-full px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white placeholder-white/40 focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
              <button
                onClick={() => setShowKeys(!showKeys)}
                className="absolute right-2 top-1/2 -translate-y-1/2 text-white/60 hover:text-white"
              >
                <FiKey className="w-4 h-4" />
              </button>
            </div>
            <div className="flex items-center gap-2 mt-1">
              <p className="text-xs text-white/40">
                Get your API key from{' '}
                <a
                  href="https://www.themoviedb.org/settings/api"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-primary-400 hover:underline"
                >
                  themoviedb.org
                </a>
              </p>
              <button
                onClick={testTMDBKey}
                disabled={Boolean(testingTMDB || !settings.providers.tmdb_api_key || settings.providers.tmdb_api_key === '' || isMasked(settings.providers.tmdb_api_key))}
                className="text-xs px-2 py-1 rounded-lg bg-white/5 hover:bg-white/10 transition disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-1"
              >
                {testingTMDB ? (
                  <>
                    <span className="animate-spin">⏳</span> Testing...
                  </>
                ) : tmdbTestResult ? (
                  tmdbTestResult.valid ? (
                    <>
                      <FiCheckCircle className="w-3 h-3 text-green-400" /> Valid
                    </>
                  ) : (
                    <>
                      <FiXCircle className="w-3 h-3 text-red-400" /> Invalid
                    </>
                  )
                ) : (
                  'Test'
                )}
              </button>
            </div>
            {tmdbTestResult && (
              <p className={`text-xs mt-1 ${tmdbTestResult.valid ? 'text-green-400' : 'text-red-400'}`}>
                {tmdbTestResult.message || (tmdbTestResult.valid ? 'API key is valid' : 'API key test failed')}
              </p>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium mb-2">TVDB API Key</label>
            <div className="relative">
              <input
                type={showKeys ? 'text' : 'password'}
                value={isMasked(settings.providers.tvdb_api_key) ? '' : (settings.providers.tvdb_api_key || '')}
                onChange={(e) =>
                  setSettings({
                    ...settings,
                    providers: { ...settings.providers, tvdb_api_key: e.target.value },
                  })
                }
                placeholder={isMasked(settings.providers.tvdb_api_key) ? 'API key is set (enter new value to change)' : 'Enter TVDB API key'}
                className="w-full px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white placeholder-white/40 focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <div className="flex items-center gap-2 mt-1">
              <button
                onClick={testTVDBKey}
                disabled={Boolean(testingTVDB || !settings.providers.tvdb_api_key || settings.providers.tvdb_api_key === '' || isMasked(settings.providers.tvdb_api_key))}
                className="text-xs px-2 py-1 rounded-lg bg-white/5 hover:bg-white/10 transition disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-1"
              >
                {testingTVDB ? (
                  <>
                    <span className="animate-spin">⏳</span> Testing...
                  </>
                ) : tvdbTestResult ? (
                  tvdbTestResult.valid ? (
                    <>
                      <FiCheckCircle className="w-3 h-3 text-green-400" /> Valid
                    </>
                  ) : (
                    <>
                      <FiXCircle className="w-3 h-3 text-red-400" /> Invalid
                    </>
                  )
                ) : (
                  'Test'
                )}
              </button>
            </div>
            {tvdbTestResult && (
              <p className={`text-xs mt-1 ${tvdbTestResult.valid ? 'text-green-400' : 'text-red-400'}`}>
                {tvdbTestResult.message || (tvdbTestResult.valid ? 'API key is valid' : 'API key test failed')}
              </p>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium mb-2">TVDB PIN (Optional)</label>
            <div className="relative">
              <input
                type={showKeys ? 'text' : 'password'}
                value={isMasked(settings.providers.tvdb_pin) ? '' : (settings.providers.tvdb_pin || '')}
                onChange={(e) =>
                  setSettings({
                    ...settings,
                    providers: { ...settings.providers, tvdb_pin: e.target.value },
                  })
                }
                placeholder={isMasked(settings.providers.tvdb_pin) ? 'PIN is set (enter new value to change)' : 'Enter TVDB PIN (optional)'}
                className="w-full px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white placeholder-white/40 focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <p className="text-xs text-white/40 mt-1">
              Get your API key from{' '}
              <a
                href="https://thetvdb.com/dashboard/account/apikey"
                target="_blank"
                rel="noopener noreferrer"
                className="text-primary-400 hover:underline"
              >
                thetvdb.com
              </a>
              . PIN is optional for most accounts.
            </p>
          </div>
        </div>

        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium mb-2">Provider Priority</label>
            <select
              multiple
              value={settings.provider_priority}
              onChange={(e) => {
                const selected = Array.from(e.target.selectedOptions, (option) => option.value)
                setSettings({ ...settings, provider_priority: selected })
              }}
              className="w-full px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white focus:outline-none focus:ring-2 focus:ring-primary-500"
              size={4}
            >
              <option value="local">Local (NFO files)</option>
              <option value="tmdb">The Movie Database</option>
              <option value="tvdb">TheTVDB</option>
            </select>
            <p className="text-xs text-white/40 mt-1">
              Select providers in order of preference (hold Ctrl/Cmd to select multiple)
            </p>
          </div>

          <div>
            <label className="block text-sm font-medium mb-2">Storage Mode</label>
            <select
              value={settings.store_mode}
              onChange={(e) => setSettings({ ...settings, store_mode: e.target.value })}
              className="w-full px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="local">Local (alongside media files)</option>
              <option value="cache">Managed Cache</option>
            </select>
          </div>

          {settings.store_mode === 'cache' && (
            <div>
              <label className="block text-sm font-medium mb-2">Cache Path</label>
              <input
                type="text"
                value={settings.cache_path || ''}
                onChange={(e) => setSettings({ ...settings, cache_path: e.target.value })}
                placeholder="/path/to/cache"
                className="w-full px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white placeholder-white/40 focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
          )}

          <div>
            <label className="block text-sm font-medium mb-2">Rating Provider</label>
            <select
              value={settings.rating_provider}
              onChange={(e) => setSettings({ ...settings, rating_provider: e.target.value })}
              className="w-full px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="imdb">IMDb</option>
              <option value="tmdb">TMDB</option>
            </select>
          </div>
        </div>
      </div>

      <div className="grid md:grid-cols-3 gap-4 pt-4 border-t border-white/10">
        <label className="flex items-center gap-3 cursor-pointer">
          <input
            type="checkbox"
            checked={settings.prefer_local}
            onChange={(e) => setSettings({ ...settings, prefer_local: e.target.checked })}
            className="w-5 h-5 rounded bg-white/5 border-white/10 text-primary-500 focus:ring-primary-500"
          />
          <span className="text-sm">Prefer Local Metadata</span>
        </label>

        <label className="flex items-center gap-3 cursor-pointer">
          <input
            type="checkbox"
            checked={settings.write_nfo}
            onChange={(e) => setSettings({ ...settings, write_nfo: e.target.checked })}
            className="w-5 h-5 rounded bg-white/5 border-white/10 text-primary-500 focus:ring-primary-500"
          />
          <span className="text-sm">Write NFO Files</span>
        </label>

        <label className="flex items-center gap-3 cursor-pointer">
          <input
            type="checkbox"
            checked={settings.write_images}
            onChange={(e) => setSettings({ ...settings, write_images: e.target.checked })}
            className="w-5 h-5 rounded bg-white/5 border-white/10 text-primary-500 focus:ring-primary-500"
          />
          <span className="text-sm">Download Images</span>
        </label>
      </div>
    </div>
  )
}

