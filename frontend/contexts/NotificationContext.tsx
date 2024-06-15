'use client'

import { createContext, useContext, useState, useCallback, ReactNode } from 'react'
import { FiCheckCircle, FiXCircle, FiInfo, FiAlertCircle } from 'react-icons/fi'

export type NotificationType = 'success' | 'error' | 'info' | 'warning'

export interface Notification {
  id: string
  type: NotificationType
  message: string
  duration?: number
}

interface NotificationContextType {
  notifications: Notification[]
  showNotification: (type: NotificationType, message: string, duration?: number) => void
  removeNotification: (id: string) => void
}

const NotificationContext = createContext<NotificationContextType | undefined>(undefined)

export function NotificationProvider({ children }: { children: ReactNode }) {
  const [notifications, setNotifications] = useState<Notification[]>([])

  const showNotification = useCallback((type: NotificationType, message: string, duration = 5000) => {
    const id = Math.random().toString(36).substring(2, 9)
    const notification: Notification = { id, type, message, duration }
    
    setNotifications((prev) => [...prev, notification])

    if (duration > 0) {
      setTimeout(() => {
        setNotifications((prev) => prev.filter((n) => n.id !== id))
      }, duration)
    }
  }, [])

  const removeNotification = useCallback((id: string) => {
    setNotifications((prev) => prev.filter((n) => n.id !== id))
  }, [])

  return (
    <NotificationContext.Provider value={{ notifications, showNotification, removeNotification }}>
      {children}
      <NotificationContainer notifications={notifications} onRemove={removeNotification} />
    </NotificationContext.Provider>
  )
}

export function useNotifications() {
  const context = useContext(NotificationContext)
  if (!context) {
    throw new Error('useNotifications must be used within NotificationProvider')
  }
  return context
}

function NotificationContainer({ notifications, onRemove }: { notifications: Notification[]; onRemove: (id: string) => void }) {
  return (
    <div className="fixed top-4 right-4 z-[9999] flex flex-col gap-3 pointer-events-none">
      {notifications.map((notification) => (
        <NotificationItem key={notification.id} notification={notification} onRemove={onRemove} />
      ))}
    </div>
  )
}

function NotificationItem({ notification, onRemove }: { notification: Notification; onRemove: (id: string) => void }) {
  const getIcon = () => {
    switch (notification.type) {
      case 'success':
        return <FiCheckCircle className="w-5 h-5" />
      case 'error':
        return <FiXCircle className="w-5 h-5" />
      case 'warning':
        return <FiAlertCircle className="w-5 h-5" />
      default:
        return <FiInfo className="w-5 h-5" />
    }
  }

  const getColors = () => {
    switch (notification.type) {
      case 'success':
        return 'bg-green-500/20 border-green-500/50 text-green-300'
      case 'error':
        return 'bg-red-500/20 border-red-500/50 text-red-300'
      case 'warning':
        return 'bg-yellow-500/20 border-yellow-500/50 text-yellow-300'
      default:
        return 'bg-blue-500/20 border-blue-500/50 text-blue-300'
    }
  }

  return (
    <div
      className={`
        pointer-events-auto
        flex items-center gap-3
        px-4 py-3
        rounded-xl
        border
        backdrop-blur-xl
        shadow-2xl
        ${getColors()}
        min-w-[300px] max-w-[400px]
      `}
      role="alert"
      style={{
        animation: 'slideIn 0.3s ease-out',
      }}
    >
      <div className="flex-shrink-0">{getIcon()}</div>
      <p className="flex-1 text-sm font-medium">{notification.message}</p>
      <button
        onClick={() => onRemove(notification.id)}
        className="flex-shrink-0 text-current/60 hover:text-current transition-colors"
        aria-label="Close notification"
      >
        <FiXCircle className="w-4 h-4" />
      </button>
    </div>
  )
}

