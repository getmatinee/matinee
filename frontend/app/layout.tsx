import type { Metadata } from 'next'
import { Inter } from 'next/font/google'
import './globals.css'
import { AuthProvider } from '@/contexts/AuthContext'
import { NotificationProvider } from '@/contexts/NotificationContext'
import AppShell from '@/components/layout/AppShell'

const inter = Inter({ subsets: ['latin'] })

const productName = process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'

export const metadata: Metadata = {
  title: `${productName} - Self-Hosted Media Server`,
  description: 'Your private streaming hub',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <body className={`${inter.className} bg-black text-white`}>
        <AuthProvider>
          <NotificationProvider>
            <AppShell>{children}</AppShell>
          </NotificationProvider>
        </AuthProvider>
      </body>
    </html>
  )
}

