'use client'

import { useEffect, useMemo, useRef, useState, useCallback } from 'react'
import { API_BASE_URL, api } from '@/lib/api'
import { FiMaximize, FiMinimize, FiSettings, FiX, FiPlay, FiPause, FiVolume2, FiVolumeX } from 'react-icons/fi'
import screenfull from 'screenfull'
import Hls from 'hls.js'

type Track = {
  id?: string
  language?: string
  codec?: string
  channels?: string
  default_track?: boolean
  forced_track?: boolean
}

const QUALITY_OPTIONS = [
  { label: 'Original', value: 'original' },
  { label: '1080p', value: '1080p' },
  { label: '720p', value: '720p' },
  { label: '480p', value: '480p' },
]

interface VideoPlayerModalProps {
  open: boolean
  onClose: () => void
  title: string
  mediaFileId?: string
  audioTracks?: Track[]
  subtitleTracks?: Track[]
  preferredAudio?: string | null
  preferredSubtitle?: string | null
  startTime?: number // Optional start time in seconds
}

export default function VideoPlayerModal({
  open,
  onClose,
  title,
  mediaFileId,
  audioTracks = [],
  subtitleTracks = [],
  preferredAudio,
  preferredSubtitle,
  startTime: initialStartTime,
}: VideoPlayerModalProps) {
  const videoRef = useRef<HTMLVideoElement>(null)
  const containerRef = useRef<HTMLDivElement>(null)
  const hlsRef = useRef<Hls | null>(null)
  const resumeTimeRef = useRef(initialStartTime ?? 0)
  const sessionRequestIdRef = useRef(0)
  const lastSaveTimeRef = useRef(0)
  const timeUpdateRafRef = useRef<number>()
  const resumeOffsetRef = useRef(0) // For HLS: offset to add to video.currentTime to get actual time
  const [quality, setQuality] = useState('original')
  const [audioTrack, setAudioTrack] = useState<string | undefined>()
  const [subtitleTrack, setSubtitleTrack] = useState<string | undefined>()
  const [streamUrl, setStreamUrl] = useState<string | null>(null)
  const [streamFormat, setStreamFormat] = useState<'hls' | 'mp4'>('mp4')
  const [loading, setLoading] = useState(false)
  const [currentTime, setCurrentTime] = useState(0)
  const [duration, setDuration] = useState<number | null>(null)
  const [isPlaying, setIsPlaying] = useState(false)
  const [isMuted, setIsMuted] = useState(false)
  const [volume, setVolume] = useState(1)
  const [showControls, setShowControls] = useState(true)
  const [isMobile, setIsMobile] = useState(false)
  const [isChangingSettings, setIsChangingSettings] = useState(false)
  const [playbackStateLoaded, setPlaybackStateLoaded] = useState(false)
  const [seeking, setSeeking] = useState(false)
  const [seekTime, setSeekTime] = useState<number | null>(null)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const controlsTimeoutRef = useRef<NodeJS.Timeout>()
  const [tracksInitialized, setTracksInitialized] = useState(false)
  const durationRef = useRef<number | null>(null)
  const openRef = useRef(open)
  const [sessionId, setSessionId] = useState<string | null>(null)
  const [streamStats, setStreamStats] = useState<{
    bitrate: number
    buffer: number
    bandwidth: number
    ready: boolean
  }>({ bitrate: 0, buffer: 0, bandwidth: 0, ready: false })
  const [retryCount, setRetryCount] = useState(0)
  const [transcodingMessage, setTranscodingMessage] = useState<string | null>(null)

  useEffect(() => {
    durationRef.current = duration
  }, [duration])

  useEffect(() => {
    openRef.current = open
  }, [open])

  const defaultAudioTrack = useMemo(() => {
    if (!audioTracks.length) return undefined
    if (preferredAudio) {
      const match = audioTracks.find((track) => track.language?.toLowerCase() === preferredAudio.toLowerCase())
      if (match?.id) return match.id
    }
    return audioTracks.find((track) => track.default_track)?.id || audioTracks[0].id
  }, [audioTracks, preferredAudio])

  const defaultSubtitleTrack = useMemo(() => {
    if (!subtitleTracks.length) return undefined
    if (preferredSubtitle) {
      const match = subtitleTracks.find((track) => track.language?.toLowerCase() === preferredSubtitle.toLowerCase())
      if (match?.id) return match.id
    }
    return subtitleTracks.find((track) => track.default_track)?.id
  }, [subtitleTracks, preferredSubtitle])

  useEffect(() => {
    setTracksInitialized(false)
  }, [mediaFileId])

  useEffect(() => {
    setAudioTrack(defaultAudioTrack)
    setSubtitleTrack(defaultSubtitleTrack)
    setTracksInitialized(true)
  }, [defaultAudioTrack, defaultSubtitleTrack])

useEffect(() => {
  if (initialStartTime && initialStartTime > 0) {
    resumeTimeRef.current = initialStartTime
    setCurrentTime(initialStartTime)
  }
}, [initialStartTime])

  // Load playback state when modal opens
  useEffect(() => {
    if (!open || !mediaFileId) {
      setPlaybackStateLoaded(false)
      return
    }

    const loadPlaybackState = async () => {
      try {
        const { data } = await api.get(`/playback/state/${mediaFileId}`)
        if (data.current_time_seconds > 0) {
          setCurrentTime(data.current_time_seconds)
          resumeTimeRef.current = data.current_time_seconds
        } else if (initialStartTime && initialStartTime > 0) {
          resumeTimeRef.current = initialStartTime
        } else {
          resumeTimeRef.current = 0
        }
        setPlaybackStateLoaded(true)
      } catch (error) {
        console.error('Failed to load playback state', error)
        setPlaybackStateLoaded(true)
      }
    }

    loadPlaybackState()
  }, [open, mediaFileId, initialStartTime])

  // Cleanup session on unmount or when modal closes
  useEffect(() => {
    if (!open && sessionId) {
      // Cleanup session when modal closes
      api.delete(`/stream/hls/${sessionId}`).catch((err) => {
        console.warn('Failed to cleanup session:', err)
      })
      setSessionId(null)
      setStreamStats({ bitrate: 0, buffer: 0, bandwidth: 0, ready: false })
    }
    return () => {
      if (sessionId) {
        // Cleanup session when component unmounts
        api.delete(`/stream/hls/${sessionId}`).catch((err) => {
          console.warn('Failed to cleanup session:', err)
        })
      }
    }
  }, [open, sessionId])

  // Poll for session stats
  useEffect(() => {
    if (!sessionId || !open) return

    const interval = setInterval(async () => {
      try {
        // Stats endpoint is handled via the wildcard route
        const { data } = await api.get(`/stream/hls/${sessionId}/stats`)
        setStreamStats((prev) => ({ ...prev, ready: data.ready || false }))
      } catch (e) {
        // Session might be cleaned up
        if ((e as any)?.response?.status === 404) {
          setSessionId(null)
        }
      }
    }, 1000)

    return () => clearInterval(interval)
  }, [sessionId, open])

  // Get HLS.js stats
  useEffect(() => {
    if (streamFormat !== 'hls') return

    const updateStats = () => {
      const hls = hlsRef.current
      if (!hls) return

      const levels = hls.levels
      const currentLevel = hls.currentLevel
      const video = videoRef.current

      if (currentLevel >= 0 && levels && levels[currentLevel]) {
        const bitrate = levels[currentLevel].bitrate || 0
        // HLS.js doesn't expose bandwidth directly, use bitrate as approximation
        const bandwidth = bitrate
        let buffer = 0

        if (video && video.buffered.length > 0) {
          const lastRange = video.buffered.length - 1
          buffer = video.buffered.end(lastRange) - video.currentTime
        }

        setStreamStats((prev) => ({
          bitrate,
          buffer: Math.max(0, buffer),
          bandwidth,
          ready: prev.ready || true,
        }))
      }
    }

    // Wait for HLS to be initialized
    const checkHls = setInterval(() => {
      if (hlsRef.current) {
        clearInterval(checkHls)
        const hls = hlsRef.current
        hls.on(Hls.Events.LEVEL_SWITCHED, updateStats)
        const statsInterval = setInterval(updateStats, 500)

        // Cleanup function
        return () => {
          hls.off(Hls.Events.LEVEL_SWITCHED, updateStats)
          clearInterval(statsInterval)
        }
      }
    }, 100)

    return () => {
      clearInterval(checkHls)
    }
  }, [streamFormat, streamUrl])

  // Detect mobile on mount
  useEffect(() => {
    const checkMobile = () => {
      setIsMobile(window.innerWidth < 768 || 'ontouchstart' in window)
    }
    checkMobile()
    window.addEventListener('resize', checkMobile)
    return () => window.removeEventListener('resize', checkMobile)
  }, [])

  // Reset controls timeout - hide after 3 seconds (keep visible on mobile)
  const resetControlsTimeout = useCallback(() => {
    if (controlsTimeoutRef.current) {
      clearTimeout(controlsTimeoutRef.current)
    }
    setShowControls(true)
    // On mobile, keep controls visible longer
    if (!isMobile) {
      controlsTimeoutRef.current = setTimeout(() => {
        setShowControls(false)
      }, 3000)
    }
  }, [isMobile])

  // Handle keyboard shortcuts
  useEffect(() => {
    if (!open) return

    const handleKeyPress = (e: KeyboardEvent) => {
      if (!videoRef.current) return

      switch (e.key) {
        case ' ':
        case 'k':
          e.preventDefault()
          if (videoRef.current.paused) {
            videoRef.current.play()
          } else {
            videoRef.current.pause()
          }
          resetControlsTimeout()
          break
        case 'f':
          e.preventDefault()
          toggleFullscreen()
          break
        case 'm':
          e.preventDefault()
          videoRef.current.muted = !videoRef.current.muted
          setIsMuted(videoRef.current.muted)
          resetControlsTimeout()
          break
        case 'ArrowLeft': {
          e.preventDefault()
          const current = videoRef.current.currentTime + (streamFormat === 'hls' ? resumeOffsetRef.current : 0)
          const target = Math.max(0, current - 10)
          if (streamFormat === 'hls') {
            handleSeek(target)
          } else {
            videoRef.current.currentTime = target
            setCurrentTime(target)
            resumeTimeRef.current = target
          }
          resetControlsTimeout()
          break
        }
        case 'ArrowRight': {
          e.preventDefault()
          const current = videoRef.current.currentTime + (streamFormat === 'hls' ? resumeOffsetRef.current : 0)
          const maxDuration = duration || videoRef.current.duration || current + 10
          const target = Math.min(maxDuration, current + 10)
          if (streamFormat === 'hls') {
            handleSeek(target)
          } else {
            videoRef.current.currentTime = target
            setCurrentTime(target)
            resumeTimeRef.current = target
          }
          resetControlsTimeout()
          break
        }
        case 'ArrowUp':
          e.preventDefault()
          const newVolume = Math.min(1, videoRef.current.volume + 0.1)
          videoRef.current.volume = newVolume
          setVolume(newVolume)
          resetControlsTimeout()
          break
        case 'ArrowDown':
          e.preventDefault()
          const lowerVolume = Math.max(0, videoRef.current.volume - 0.1)
          videoRef.current.volume = lowerVolume
          setVolume(lowerVolume)
          resetControlsTimeout()
          break
      }
    }

    window.addEventListener('keydown', handleKeyPress)
    return () => window.removeEventListener('keydown', handleKeyPress)
  }, [open, streamFormat, duration])

  // Update current time and save playback state
  useEffect(() => {
    if (!videoRef.current || !open) return
    const video = videoRef.current

    const updateTime = () => {
      if (timeUpdateRafRef.current) {
        cancelAnimationFrame(timeUpdateRafRef.current)
      }
      timeUpdateRafRef.current = requestAnimationFrame(() => {
        if (!isNaN(video.currentTime) && !seeking && videoRef.current) {
          // For HLS, add resume offset to get actual time in the original video
          const actualTime = video.currentTime + (streamFormat === 'hls' ? resumeOffsetRef.current : 0)
          setCurrentTime(actualTime)
          resumeTimeRef.current = actualTime
        }
      })
    }

    const savePlaybackState = async () => {
      if (!mediaFileId || !videoRef.current || seeking) return
      const now = Date.now()
      if (now - lastSaveTimeRef.current < 10000) return // Increased to 10 seconds
      
      const actualTime = videoRef.current.currentTime + (streamFormat === 'hls' ? resumeOffsetRef.current : 0)
      const dur = durationRef.current || videoRef.current.duration
      if (actualTime > 0 && dur && dur > 0) {
        const watched = actualTime / dur >= 0.9
        try {
          lastSaveTimeRef.current = now
          await api.put('/playback/state', {
            media_file_id: mediaFileId,
            current_time_seconds: actualTime,
            watched,
          })
        } catch (error) {
          console.error('Failed to save playback state', error)
        }
      }
    }

    video.addEventListener('timeupdate', updateTime)
    video.addEventListener('play', () => {
      setIsPlaying(true)
      resetControlsTimeout()
    })
    video.addEventListener('pause', () => {
      setIsPlaying(false)
      setShowControls(true)
    })
    video.addEventListener('volumechange', () => {
      setIsMuted(video.muted)
      setVolume(video.volume)
    })

    const saveInterval = setInterval(savePlaybackState, 10000) // Increased to 10 seconds

    return () => {
      video.removeEventListener('timeupdate', updateTime)
      clearInterval(saveInterval)
      if (timeUpdateRafRef.current) {
        cancelAnimationFrame(timeUpdateRafRef.current)
      }
      if (controlsTimeoutRef.current) {
        clearTimeout(controlsTimeoutRef.current)
      }
      // Final save on unmount
      if (videoRef.current && mediaFileId && !seeking) {
        const actualTime = videoRef.current.currentTime + (streamFormat === 'hls' ? resumeOffsetRef.current : 0)
        const dur = durationRef.current || videoRef.current.duration
        if (actualTime > 0 && dur && dur > 0) {
          const watched = actualTime / dur >= 0.9
          api.put('/playback/state', {
            media_file_id: mediaFileId,
            current_time_seconds: actualTime,
            watched,
          }).catch(console.error)
        }
      }
    }
  }, [open, mediaFileId, resetControlsTimeout]) // Removed 'seeking' from dependencies to prevent interval recreation

  const destroyHls = useCallback(() => {
    if (hlsRef.current) {
      try {
        hlsRef.current.destroy()
      } catch (err) {
        console.warn('[HLS] Failed to destroy instance', err)
      }
      hlsRef.current = null
    }
  }, [])

  const waitForVideoElement = useCallback(async () => {
    if (videoRef.current) {
      return videoRef.current
    }
    return new Promise<HTMLVideoElement>((resolve, reject) => {
      const maxWaitMs = 3000
      const interval = 50
      let waited = 0

      const check = () => {
        if (!openRef.current) {
          reject(new Error('Player closed'))
          return
        }
        if (videoRef.current) {
          resolve(videoRef.current)
          return
        }
        if (waited >= maxWaitMs) {
          reject(new Error('Video element not ready'))
          return
        }
        waited += interval
        setTimeout(check, interval)
      }

      check()
    })
  }, [])

  const attachHls = useCallback(
    (video: HTMLVideoElement, url: string, startAt: number, knownDuration?: number) => {
      console.log('[HLS] Initializing HLS player', { url, startAt, knownDuration })
      destroyHls()
      video.pause()
      video.removeAttribute('src')
      video.load()

      if (Hls.isSupported()) {
        const hls = new Hls({
          enableWorker: true,
          lowLatencyMode: false,
          maxBufferLength: 10, // Reduced for faster startup
          maxMaxBufferLength: 20, // Reduced for faster startup
          maxBufferSize: 20 * 1000 * 1000, // 20MB instead of 40MB
          fragLoadingTimeOut: 20000,
          manifestLoadingTimeOut: 20000,
          xhrSetup: (xhr) => {
            xhr.withCredentials = false
          },
        })

        hlsRef.current = hls

        // Track if playback has started for this session
        let playbackStarted = false
        
        // Fallback timeout reference
        let playbackTimeout: NodeJS.Timeout | null = null

        hls.on(Hls.Events.MEDIA_ATTACHED, () => {
          console.log('[HLS] Media attached, loading source:', url)
          hls.loadSource(url)
        })

        hls.on(Hls.Events.MANIFEST_PARSED, (event: string, data: any) => {
          console.log('[HLS] Manifest parsed', { levels: data.levels?.length, audioTracks: data.audioTracks?.length })
          if (knownDuration && knownDuration > 0) {
            setDuration(knownDuration)
          }
          setTranscodingMessage(null) // Clear transcoding message when manifest is parsed
          setRetryCount(0) // Reset retry count on success
          setLoading(false)
          setSeeking(false)
          // Don't try to start playback here - wait for buffer to be ready
        })

        hls.on(Hls.Events.LEVEL_LOADED, (_event: string, data: any) => {
          const totalDuration = data?.details?.totalduration
          console.log('[HLS] Level loaded', { totalDuration })
          // Note: This is the playlist duration, not the full video duration
          // We should get the full duration from the backend or database
          if (totalDuration && totalDuration > 0 && !knownDuration) {
            // Only set if we don't have a better duration from backend
            setDuration(totalDuration)
          }
        })

        hls.on(Hls.Events.FRAG_LOADED, () => {
          console.log('[HLS] Fragment loaded')
        })

        hls.on(Hls.Events.FRAG_PARSED, () => {
          console.log('[HLS] Fragment parsed')
        })

        // CRITICAL FIX: Start playback when we have buffered data
        hls.on(Hls.Events.BUFFER_APPENDED, () => {
          console.log('[HLS] Buffer appended, readyState:', video.readyState, 'buffered:', video.buffered.length, 'playbackStarted:', playbackStarted)
          
          if (!playbackStarted && video.buffered.length > 0) {
            try {
              const lastRange = video.buffered.length - 1
              const bufferedEnd = video.buffered.end(lastRange)
              const bufferedStart = video.buffered.start(lastRange)
              const bufferDuration = bufferedEnd - bufferedStart
              console.log('[HLS] Have buffer from', bufferedStart, 'to', bufferedEnd, 'seconds, startAt:', startAt)
              
              // Allow readyState >= 1 if we have sufficient buffer (>= 1 second), otherwise require readyState >= 2
              const hasEnoughData = video.readyState >= 2 || (video.readyState >= 1 && bufferDuration >= 1.0)
              
              if (!hasEnoughData) {
                console.log('[HLS] Waiting for more data, readyState:', video.readyState, 'buffer:', bufferDuration.toFixed(2), 's')
                return
              }
              
              // If we need to seek to resume position
              if (startAt > 0) {
                // Wait until we have buffered past the start position
                if (bufferedEnd >= startAt && bufferedStart <= startAt) {
                  console.log('[HLS] Seeking to resume position:', startAt)
                  setSeeking(true)
                  video.currentTime = startAt
                  // Wait for seek to complete
                  const onSeeked = () => {
                    video.removeEventListener('seeked', onSeeked)
                    playbackStarted = true
                    setLoading(false)
                    setSeeking(false)
                    if (playbackTimeout) {
                      clearTimeout(playbackTimeout)
                      playbackTimeout = null
                    }
                    video.play().catch((err) => {
                      if (err.name !== 'AbortError') {
                        console.error('[HLS] Auto-play blocked:', err)
                      }
                    })
                  }
                  video.addEventListener('seeked', onSeeked)
                } else {
                  console.log('[HLS] Waiting for more buffer, have:', bufferedStart, '-', bufferedEnd, 'need:', startAt)
                }
              } else {
                // No resume, start playing as soon as we have sufficient buffer
                // Wait for at least 0.5 seconds of buffer before starting
                if (bufferedEnd > 0.5 && !isNaN(bufferedEnd) && isFinite(bufferedEnd)) {
                  console.log('[HLS] Starting playback, buffer:', bufferedStart, '-', bufferedEnd)
                  playbackStarted = true
                  setLoading(false)
                  setSeeking(false)
                  if (playbackTimeout) {
                    clearTimeout(playbackTimeout)
                    playbackTimeout = null
                  }
                  video.play().catch((err) => {
                    if (err.name !== 'AbortError') {
                      console.error('[HLS] Auto-play blocked:', err)
                    }
                  })
                } else {
                  console.log('[HLS] Waiting for more buffer, have:', bufferedEnd, 'seconds, need at least 0.5')
                }
              }
            } catch (err) {
              console.error('[HLS] Error checking buffer:', err)
            }
          }
        })
        
        // Fallback: Try to start playback when readyState changes
        const tryStartOnReadyState = () => {
          if (!playbackStarted && video.buffered.length > 0) {
            try {
              const lastRange = video.buffered.length - 1
              const bufferedEnd = video.buffered.end(lastRange)
              const bufferedStart = video.buffered.start(lastRange)
              
              if (startAt > 0) {
                if (bufferedEnd >= startAt && bufferedStart <= startAt) {
                  console.log('[HLS] readyState change: Seeking to resume position:', startAt)
                  video.currentTime = startAt
                  playbackStarted = true
                  setLoading(false)
                  if (playbackTimeout) {
                    clearTimeout(playbackTimeout)
                    playbackTimeout = null
                  }
                  video.play().catch(console.error)
                }
              } else if (bufferedEnd > 0 && !isNaN(bufferedEnd) && isFinite(bufferedEnd)) {
                console.log('[HLS] readyState change: Starting playback')
                playbackStarted = true
                setLoading(false)
                if (playbackTimeout) {
                  clearTimeout(playbackTimeout)
                  playbackTimeout = null
                }
                video.play().catch(console.error)
              }
            } catch (err) {
              console.error('[HLS] Error in readyState handler:', err)
            }
          }
        }
        
        video.addEventListener('loadeddata', tryStartOnReadyState, { once: true })
        video.addEventListener('canplay', tryStartOnReadyState, { once: true })
        video.addEventListener('canplaythrough', tryStartOnReadyState, { once: true })
        
        // Fallback timeout: Force playback start after 3 seconds if it hasn't started
        playbackTimeout = setTimeout(() => {
          if (!playbackStarted && video.buffered.length > 0) {
            console.log('[HLS] Timeout fallback: Forcing playback start')
            try {
              const lastRange = video.buffered.length - 1
              const bufferedEnd = video.buffered.end(lastRange)
              if (startAt > 0 && bufferedEnd >= startAt) {
                video.currentTime = startAt
              } else if (startAt === 0 && bufferedEnd > 0) {
                video.currentTime = 0
              }
              playbackStarted = true
              setLoading(false)
              video.play().catch((err) => {
                console.error('[HLS] Timeout fallback play failed:', err)
              })
            } catch (err) {
              console.error('[HLS] Timeout fallback error:', err)
            }
          }
        }, 3000)

        let retryAttempts = 0
        const maxRetries = 5

        hls.on(Hls.Events.ERROR, (_event: string, errorData: any) => {
          console.error('[HLS] Error event', {
            type: errorData.type,
            details: errorData.details,
            fatal: errorData.fatal,
            error: errorData.error,
          })
          
          if (errorData.details === 'bufferStalledError' || errorData.details === 'bufferSeekOverHole') {
            console.warn('[HLS] Non-fatal buffer error, ignoring')
            return
          }

          // Handle manifest parsing errors (no levels found)
          if (errorData.details === 'manifestParsingError' && errorData.error?.message?.includes('no levels found')) {
            console.warn('[HLS] Manifest parsing error - playlist may not be ready yet')
            setTranscodingMessage('Preparing stream...')
            // Retry with exponential backoff
            if (retryAttempts < maxRetries) {
              retryAttempts++
              const delay = Math.min(1000 * Math.pow(2, retryAttempts - 1), 10000) // Max 10s
              setTimeout(() => {
                console.log(`[HLS] Retrying load (attempt ${retryAttempts}/${maxRetries}) after ${delay}ms`)
                try {
                  hls.loadSource(url)
                } catch (err) {
                  console.error('[HLS] Failed to retry load:', err)
                }
              }, delay)
              return
            } else {
              setErrorMessage('Stream is taking longer than expected. Please refresh the page.')
              setLoading(false)
              setSeeking(false)
              return
            }
          }

          if (errorData.fatal) {
            switch (errorData.type) {
              case Hls.ErrorTypes.NETWORK_ERROR:
                console.warn('[HLS] Network error, restarting load')
                if (retryAttempts < maxRetries) {
                  retryAttempts++
                  const delay = Math.min(1000 * Math.pow(2, retryAttempts - 1), 10000)
                  setTimeout(() => {
                    try {
                      hls.startLoad()
                    } catch (err) {
                      console.error('[HLS] Failed to restart:', err)
                    }
                  }, delay)
                } else {
                  setErrorMessage('Network error. Please check your connection and retry.')
                  setLoading(false)
                  setSeeking(false)
                }
                break
              case Hls.ErrorTypes.MEDIA_ERROR:
                console.warn('[HLS] Media error, attempting recovery')
                try {
                  hls.recoverMediaError()
                } catch (err) {
                  console.error('[HLS] Failed to recover:', err)
                  setErrorMessage('Media error. Please retry.')
                  setLoading(false)
                  setSeeking(false)
                }
                break
              default:
                console.error('[HLS] Fatal error, tearing down:', errorData)
                setErrorMessage('Stream error. Please retry.')
                setLoading(false)
                setSeeking(false)
                destroyHls()
                break
            }
          }
        })

        console.log('[HLS] Attaching media element')
        hls.attachMedia(video)
      } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
        video.src = url
        video.addEventListener(
          'loadedmetadata',
          () => {
            if (startAt > 0) {
              video.currentTime = startAt
            }
            setLoading(false)
            setSeeking(false)
            video.play().catch((err) => console.error('Failed to play HLS natively', err))
          },
          { once: true },
        )
      } else {
        setErrorMessage('HLS is not supported in this browser.')
        setLoading(false)
        setSeeking(false)
      }
    },
    [destroyHls],
  )

  const attachMp4 = useCallback(
    (video: HTMLVideoElement, url: string, startAt: number, knownDuration?: number) => {
      destroyHls()
      video.pause()
      video.src = url

      const finalizePlayback = () => {
        if (knownDuration && knownDuration > 0) {
          setDuration(knownDuration)
        } else if (video.duration && video.duration > 0 && !durationRef.current) {
          setDuration(video.duration)
        }
        if (startAt > 0) {
          video.currentTime = startAt
        }
        setLoading(false)
        setSeeking(false)
        video.play().catch((err) => console.error('Failed to play MP4 stream', err))
      }

      if (video.readyState >= 2) {
        finalizePlayback()
      } else {
        video.addEventListener('canplay', finalizePlayback, { once: true })
        setTimeout(() => {
          if (video.readyState >= 2) {
            finalizePlayback()
          }
        }, 1500)
      }
    },
    [destroyHls],
  )

  const startStream = useCallback(
    async (options?: { startTime?: number }) => {
      if (!mediaFileId) return
      if (!playbackStateLoaded && !(initialStartTime && initialStartTime > 0)) {
        return
      }

      const desiredStart =
        typeof options?.startTime === 'number'
          ? Math.max(options.startTime, 0)
          : resumeTimeRef.current || 0

      resumeTimeRef.current = desiredStart
      setSeekTime(desiredStart > 0 ? desiredStart : null)
      setLoading(true)
      setErrorMessage(null)
      setIsChangingSettings(true)

      if (videoRef.current) {
        try {
          videoRef.current.pause()
        } catch (err) {
          console.warn('Failed to pause video before switching stream', err)
        }
      }

      const requestId = ++sessionRequestIdRef.current

      try {
        console.log('[Stream] Creating session', { mediaFileId, quality, audioTrack, subtitleTrack, desiredStart })
        const payload: Record<string, unknown> = {
          media_file_id: mediaFileId,
          quality,
          audio_track_id: audioTrack,
          subtitle_track_id: subtitleTrack,
        }
        if (desiredStart > 0) {
          payload.start_time = desiredStart
        }

        const { data } = await api.post('/stream/sessions', payload)
        console.log('[Stream] Session created', { url: data.url, format: data.format, duration: data.duration })
        if (requestId !== sessionRequestIdRef.current) {
          return
        }

        // Extract session ID from URL (format: /api/stream/hls/{sessionId}/playlist.m3u8?token=...)
        let extractedSessionId: string | null = null
        if (data.url) {
          const urlMatch = data.url.match(/\/stream\/hls\/([^\/]+)\//)
          if (urlMatch && urlMatch[1]) {
            extractedSessionId = urlMatch[1]
            setSessionId(extractedSessionId)
          }
        }

        let videoElement: HTMLVideoElement | null = null
        try {
          videoElement = await waitForVideoElement()
        } catch (videoErr) {
          console.error('Video element not ready', videoErr)
          setLoading(false)
          setSeeking(false)
          return
        }
        if (!videoElement) {
          setLoading(false)
          setSeeking(false)
          return
        }

        const newUrl = `${API_BASE_URL}${data.url}`
        const format = (data.format as 'hls' | 'mp4') || 'mp4'
        setStreamUrl(newUrl)
        setStreamFormat(format)
        if (data.duration) {
          setDuration(data.duration)
        }

        if (format === 'hls') {
          // For HLS, playlist starts at 0 but represents content from desiredStart
          resumeOffsetRef.current = desiredStart
          attachHls(videoElement, newUrl, desiredStart, data.duration) // Pass desiredStart, not 0!
        } else {
          resumeOffsetRef.current = 0
          attachMp4(videoElement, newUrl, desiredStart, data.duration)
        }
      } catch (error) {
        if (requestId === sessionRequestIdRef.current) {
          console.error('Failed to start stream session', error)
          setErrorMessage('Unable to start playback. Please try again.')
          setLoading(false)
          setSeeking(false)
        }
      } finally {
        if (requestId === sessionRequestIdRef.current) {
          setIsChangingSettings(false)
        }
      }
    },
    [mediaFileId, quality, audioTrack, subtitleTrack, playbackStateLoaded, initialStartTime, attachHls, attachMp4, waitForVideoElement],
  )

  const handleSeek = useCallback(
    async (newTime: number) => {
      if (!videoRef.current || !mediaFileId) return

      resumeTimeRef.current = newTime
      setCurrentTime(newTime)

      if (streamFormat === 'mp4') {
        videoRef.current.currentTime = newTime
        setSeeking(false)
        setSeekTime(null)
        return
      }

      // For HLS, only create new session if seek is > 10 seconds away
      const currentTime = videoRef.current.currentTime + resumeOffsetRef.current
      const seekDistance = Math.abs(newTime - currentTime)
      
      if (seekDistance < 10 && videoRef.current.buffered.length > 0) {
        // Small seek - try native seek first
        const relativeSeek = newTime - resumeOffsetRef.current
        if (relativeSeek >= 0) {
          try {
            videoRef.current.currentTime = relativeSeek
            setSeeking(false)
            return
          } catch (err) {
            console.warn('[HLS] Native seek failed, creating new session', err)
          }
        }
      }

      // Large seek or native seek failed - create new session
      setSeeking(true)
      setSeekTime(newTime)
      await startStream({ startTime: newTime })
    },
    [mediaFileId, startStream, streamFormat],
  )

  useEffect(() => {
    if (!open || !mediaFileId) return
    if (!tracksInitialized) return
    if (!playbackStateLoaded && !(initialStartTime && initialStartTime > 0)) {
      return
    }

    startStream()
  }, [open, mediaFileId, playbackStateLoaded, initialStartTime, tracksInitialized, startStream])

  // Cleanup HLS on unmount or when stream changes
  useEffect(() => {
    return () => {
      destroyHls()
    }
  }, [destroyHls])

  useEffect(() => {
    if (!open) {
      destroyHls()
      sessionRequestIdRef.current++
      if (videoRef.current) {
        videoRef.current.pause()
        videoRef.current.removeAttribute('src')
        videoRef.current.load()
      }
      resumeTimeRef.current = initialStartTime ?? 0
      setStreamUrl(null)
      setStreamFormat('mp4')
      setQuality('original')
      setCurrentTime(0)
      setSeeking(false)
      setLoading(false)
      setErrorMessage(null)
    setTracksInitialized(false)
      return
    }
  }, [open, destroyHls, initialStartTime])

  if (!open) return null

  const toggleFullscreen = () => {
    if (!screenfull.isEnabled || !containerRef.current) return
    if (screenfull.isFullscreen) {
      screenfull.exit()
    } else {
      screenfull.request(containerRef.current)
    }
    resetControlsTimeout()
  }

  const togglePlayPause = () => {
    if (!videoRef.current) return
    if (videoRef.current.paused) {
      videoRef.current.play()
    } else {
      videoRef.current.pause()
    }
    resetControlsTimeout()
  }

  const toggleMute = () => {
    if (!videoRef.current) return
    videoRef.current.muted = !videoRef.current.muted
    resetControlsTimeout()
  }

  const handleVolumeChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!videoRef.current) return
    const newVolume = parseFloat(e.target.value)
    videoRef.current.volume = newVolume
    setVolume(newVolume)
    resetControlsTimeout()
  }

  const formatTime = (seconds: number) => {
    const h = Math.floor(seconds / 3600)
    const m = Math.floor((seconds % 3600) / 60)
    const s = Math.floor(seconds % 60)
    if (h > 0) {
      return `${h}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
    }
    return `${m}:${s.toString().padStart(2, '0')}`
  }

  const displayDuration = duration || (videoRef.current?.duration && videoRef.current.duration > 0 ? videoRef.current.duration : null)
  const progress = displayDuration ? (currentTime / displayDuration) * 100 : 0

  return (
    <div 
      className="fixed inset-0 z-50 backdrop-blur-xl flex items-center justify-center p-4" 
      style={{ marginTop: 0 }}
      onMouseMove={resetControlsTimeout}
      onClick={() => {
        if (!showControls) {
          resetControlsTimeout()
        }
      }}
    >
      <div
        ref={containerRef}
        className="relative w-full max-w-7xl bg-[#050910] border border-white/10 rounded-3xl overflow-hidden flex flex-col"
        style={{ 
          height: 'min(90vh, calc(100vw * 9 / 16))',
          maxHeight: '90vh',
          minHeight: 'min(400px, 50vh)'
        }}
      >
        <header className={`flex items-center justify-between px-6 py-4 border-b border-white/10 transition-opacity ${showControls || isMobile ? 'opacity-100' : 'opacity-0'}`}>
          <div>
            <p className="text-xs uppercase tracking-[0.4em] text-white/50">Now playing</p>
            <h2 className="text-2xl font-semibold">{title}</h2>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={toggleFullscreen}
              className="p-2 rounded-xl bg-white/5 hover:bg-white/10 transition text-white/80"
            >
              {screenfull.isEnabled && screenfull.isFullscreen ? <FiMinimize /> : <FiMaximize />}
            </button>
            <button
              onClick={onClose}
              className="p-2 rounded-xl bg-white/5 hover:bg-white/10 transition text-white/80"
            >
              <FiX />
            </button>
          </div>
        </header>

        <div 
          className="flex-1 bg-black relative group"
          style={{ 
            width: '100%',
            height: '100%',
            minHeight: 0
          }}
          onMouseEnter={resetControlsTimeout}
          onTouchStart={resetControlsTimeout}
        >
          {loading && (
            <div className="absolute inset-0 flex items-center justify-center text-white/60 text-sm z-10">
              {seeking ? 'Seeking...' : transcodingMessage || 'Preparing stream…'}
            </div>
          )}
          {transcodingMessage && !loading && (
            <div className="absolute inset-0 flex items-center justify-center text-yellow-300 text-sm z-10 text-center px-6">
              {transcodingMessage}
            </div>
          )}
          {errorMessage && !loading && !transcodingMessage && (
            <div className="absolute inset-0 flex items-center justify-center text-red-300 text-sm z-10 text-center px-6">
              {errorMessage}
            </div>
          )}
          <video 
            ref={videoRef} 
            className="w-full h-full object-contain"
            style={{ visibility: streamUrl ? 'visible' : 'hidden' }}
            controls={false}
            playsInline
            src={streamFormat === 'hls' ? undefined : streamUrl || undefined}
            preload="metadata"
            crossOrigin="anonymous"
            onLoadedMetadata={(e) => {
              const video = e.currentTarget
              const finalDuration = duration || video.duration
              if (finalDuration && finalDuration > 0 && !duration) {
                setDuration(finalDuration)
              }
              const targetDuration = duration && duration > 0 ? duration : finalDuration
              if (targetDuration && targetDuration > 0) {
                Object.defineProperty(video, 'duration', {
                  get: () => targetDuration,
                  configurable: true,
                })
              }
              const targetTime =
                seekTime ?? (resumeTimeRef.current > 0 ? resumeTimeRef.current : currentTime > 0 ? currentTime : null)
              if (typeof targetTime === 'number' && targetTime > 0) {
                video.currentTime = targetTime
                resumeTimeRef.current = targetTime
                if (seekTime !== null) {
                  setSeekTime(null)
                }
              }
            }}
            onDurationChange={(e) => {
              const video = e.currentTarget
              if (duration && duration > 0) {
                Object.defineProperty(video, 'duration', {
                  get: () => duration,
                  configurable: true,
                })
              } else if (video.duration && video.duration > 0 && !duration) {
                setDuration(video.duration)
              }
            }}
            onCanPlay={() => {
              if (videoRef.current && !seeking) {
                const targetTime =
                  seekTime ??
                  (resumeTimeRef.current > 0 ? resumeTimeRef.current : currentTime > 0 ? currentTime : null)
                if (typeof targetTime === 'number' && targetTime > 0) {
                  videoRef.current.currentTime = targetTime
                  resumeTimeRef.current = targetTime
                }
                if (seekTime !== null) {
                  setSeekTime(null)
                }
              }
            }}
            onSeeking={() => {
              if (videoRef.current) {
                const actualTime = videoRef.current.currentTime + (streamFormat === 'hls' ? resumeOffsetRef.current : 0)
                setCurrentTime(actualTime)
                resumeTimeRef.current = actualTime
              }
              if (!seeking) {
                setSeeking(true)
              }
            }}
            onSeeked={() => {
              if (videoRef.current) {
                const actualTime = videoRef.current.currentTime + (streamFormat === 'hls' ? resumeOffsetRef.current : 0)
                setCurrentTime(actualTime)
                resumeTimeRef.current = actualTime
              }
              setSeeking(false)
            }}
          >
            Your browser does not support streaming playback.
          </video>
          
          {/* Custom Controls Overlay */}
          <div className={`absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent transition-opacity ${showControls || isMobile ? 'opacity-100' : 'opacity-0'} pointer-events-none`}>
            {/* Center Indicators */}
            {(loading || seeking) && (
              <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
                <div className="w-14 h-14 rounded-full border-4 border-white/30 border-t-white animate-spin" />
              </div>
            )}
            {!loading && !seeking && !isPlaying && (
              <div className="absolute inset-0 flex items-center justify-center pointer-events-auto">
                <button
                  onClick={togglePlayPause}
                  className="w-20 h-20 rounded-full bg-black/60 backdrop-blur-sm flex items-center justify-center hover:bg-black/80 transition text-white"
                >
                  <FiPlay className="w-10 h-10 ml-1" />
                </button>
              </div>
            )}

            {/* Bottom Controls */}
            <div className="absolute bottom-0 left-0 right-0 p-6 pointer-events-auto">
              {/* Progress Bar */}
              <div className="mb-4">
                <input
                  type="range"
                  min="0"
                  max={displayDuration || 100}
                  value={currentTime}
                  step="0.1"
                  onChange={(e) => {
                    const newTime = parseFloat(e.target.value)
                    setCurrentTime(newTime)
                    setSeeking(true)
                    resumeTimeRef.current = newTime
                  }}
                  onMouseDown={() => {
                    setSeeking(true)
                    if (videoRef.current) {
                      videoRef.current.pause()
                    }
                  }}
                  onMouseUp={(e) => {
                    const newTime = parseFloat((e.target as HTMLInputElement).value)
                    handleSeek(newTime)
                  }}
                  onTouchStart={() => {
                    setSeeking(true)
                    if (videoRef.current) {
                      videoRef.current.pause()
                    }
                  }}
                  onTouchEnd={(e) => {
                    const newTime = parseFloat((e.target as HTMLInputElement).value)
                    handleSeek(newTime)
                  }}
                  className="w-full h-2 bg-white/20 rounded-lg appearance-none cursor-pointer accent-primary-500 hover:h-3 transition-all"
                  style={{
                    background: `linear-gradient(to right, rgb(59 130 246) 0%, rgb(59 130 246) ${progress}%, rgba(255,255,255,0.2) ${progress}%, rgba(255,255,255,0.2) 100%)`
                  }}
                />
              </div>

              {/* Control Bar */}
              <div className="flex items-center gap-4">
                <button
                  onClick={togglePlayPause}
                  className="p-2 rounded-lg bg-white/10 hover:bg-white/20 transition"
                >
                  {isPlaying ? <FiPause className="w-5 h-5" /> : <FiPlay className="w-5 h-5" />}
                </button>

                <button
                  onClick={toggleMute}
                  className="p-2 rounded-lg bg-white/10 hover:bg-white/20 transition"
                >
                  {isMuted ? <FiVolumeX className="w-5 h-5" /> : <FiVolume2 className="w-5 h-5" />}
                </button>

                <input
                  type="range"
                  min="0"
                  max="1"
                  step="0.01"
                  value={volume}
                  onChange={handleVolumeChange}
                  className="w-24 h-1 bg-white/20 rounded-lg appearance-none cursor-pointer accent-primary-500"
                />

                <div className="text-sm text-white/80 font-mono">
                  {formatTime(currentTime)} / {(() => {
                    const displayDuration = duration || (videoRef.current?.duration && videoRef.current.duration > 0 ? videoRef.current.duration : null)
                    return displayDuration ? formatTime(displayDuration) : '--:--'
                  })()}
                </div>

                {/* Streaming Stats */}
                {streamFormat === 'hls' && streamStats.ready && (
                  <div className="text-xs text-white/60 font-mono space-x-3">
                    {streamStats.bitrate > 0 && (
                      <span>Bitrate: {(streamStats.bitrate / 1000).toFixed(0)}k</span>
                    )}
                    {streamStats.buffer > 0 && (
                      <span>Buffer: {streamStats.buffer.toFixed(1)}s</span>
                    )}
                    {streamStats.bandwidth > 0 && (
                      <span>BW: {(streamStats.bandwidth / 1000).toFixed(0)}k</span>
                    )}
                  </div>
                )}

                <div className="flex-1" />

                <div className="flex flex-wrap gap-3 items-center">
                  <Selector
                    icon={<FiSettings />}
                    label="Quality"
                    value={quality}
                    options={QUALITY_OPTIONS}
                    onChange={setQuality}
                  />
                  {audioTracks.length > 0 && (
                    <Selector
                      label="Audio"
                      value={audioTrack}
                      options={audioTracks.map((track) => ({
                        label: track.language ? track.language.toUpperCase() : track.codec || 'Track',
                        value: track.id,
                      }))}
                      onChange={(value) => setAudioTrack(value || undefined)}
                    />
                  )}
                  {subtitleTracks.length > 0 && (
                    <Selector
                      label="Subtitles"
                      value={subtitleTrack}
                      allowNone
                      options={subtitleTracks.map((track) => ({
                        label: track.language ? track.language.toUpperCase() : track.codec || 'Track',
                        value: track.id,
                      }))}
                      onChange={(value) => setSubtitleTrack(value || undefined)}
                    />
                  )}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

interface SelectorProps {
  label: string
  value?: string
  options: { label: string; value?: string }[]
  onChange: (value: string) => void
  icon?: React.ReactNode
  allowNone?: boolean
}

function Selector({ label, value, options, onChange, icon, allowNone }: SelectorProps) {
  return (
    <label className="text-xs uppercase tracking-[0.3em] text-white/40 flex items-center gap-2">
      {icon}
      <span>{label}</span>
      <select
        value={value || ''}
        onChange={(e) => onChange(e.target.value)}
        className="ml-2 bg-white/5 border border-white/10 rounded-xl px-3 py-2 text-sm text-white focus:outline-none focus:border-primary-400"
      >
        {allowNone && <option value="">None</option>}
        {options.map((option) => (
          <option key={option.value || option.label} value={option.value || ''}>
            {option.label}
          </option>
        ))}
      </select>
    </label>
  )
}
