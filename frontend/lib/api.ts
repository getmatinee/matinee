import axios, { AxiosRequestConfig } from 'axios'

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api'
export const API_BASE_URL = API_URL.replace(/\/api$/, '')

export const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Global request deduplication cache (persists across renders)
const requestCache = new Map<string, { promise: Promise<any>; timestamp: number }>()
const CACHE_TTL = 2000 // 2 second cache to prevent rapid duplicate requests

// Clean up old cache entries periodically
if (typeof window !== 'undefined') {
  setInterval(() => {
    const now = Date.now()
    const keysToDelete: string[] = []
    requestCache.forEach((value, key) => {
      if (now - value.timestamp > CACHE_TTL) {
        keysToDelete.push(key)
      }
    })
    keysToDelete.forEach(key => requestCache.delete(key))
  }, 5000)
}

// Add token to requests if available
api.interceptors.request.use((config) => {
  if (typeof window !== 'undefined') {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
  }
  return config
})

// Request deduplication at response level
api.interceptors.response.use(
  (response) => {
    // Request was successful, cache will be cleaned up by the interceptor
    return response
  },
  (error) => {
    // Clean up cache on error
    if (error.config) {
      const requestKey = `${error.config.method?.toUpperCase()}_${error.config.url}_${JSON.stringify(error.config.params || {})}_${JSON.stringify(error.config.data || {})}`
      requestCache.delete(requestKey)
    }
    
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

// Wrapper function for making requests with deduplication
const makeRequest = async (config: AxiosRequestConfig): Promise<any> => {
  const requestKey = `${config.method?.toUpperCase()}_${config.url}_${JSON.stringify(config.params || {})}_${JSON.stringify(config.data || {})}`
  
  // Check if there's a recent cached request
  const cached = requestCache.get(requestKey)
  if (cached && Date.now() - cached.timestamp < CACHE_TTL) {
    // Return the cached promise
    return cached.promise
  }
  
  // Create a new request promise
  const requestPromise = api.request(config)
    .then((response) => {
      // Clean up cache after a short delay
      setTimeout(() => {
        requestCache.delete(requestKey)
      }, CACHE_TTL)
      return response
    })
    .catch((error) => {
      // Clean up cache on error
      requestCache.delete(requestKey)
      throw error
    })
  
  // Cache the promise
  requestCache.set(requestKey, {
    promise: requestPromise,
    timestamp: Date.now(),
  })
  
  return requestPromise
}

// Override axios methods to use deduplication
const originalGet = api.get
const originalPost = api.post
const originalPut = api.put
const originalDelete = api.delete

api.get = function(url: string, config?: AxiosRequestConfig) {
  return makeRequest({ ...config, method: 'GET', url })
}

api.post = function(url: string, data?: any, config?: AxiosRequestConfig) {
  return makeRequest({ ...config, method: 'POST', url, data })
}

api.put = function(url: string, data?: any, config?: AxiosRequestConfig) {
  return makeRequest({ ...config, method: 'PUT', url, data })
}

api.delete = function(url: string, config?: AxiosRequestConfig) {
  return makeRequest({ ...config, method: 'DELETE', url })
}
