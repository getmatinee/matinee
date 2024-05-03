export default function Home() {
  return (
    <section className="rounded-3xl bg-gradient-to-r from-primary-900/60 via-primary-600/40 to-transparent border border-white/10 p-8 backdrop-blur">
      <p className="text-sm uppercase tracking-widest text-white/70 mb-2">Your private cinema</p>
      <h1 className="text-4xl md:text-5xl font-semibold mb-4">
        Welcome to <span className="text-primary-300">{process.env.NEXT_PUBLIC_PRODUCT_NAME || 'goFlix'}</span>
      </h1>
      <p className="text-white/70 max-w-3xl">
        Organize movies, shows, music, and more with a premium UI, powerful library controls, and future-ready
        streaming.
      </p>
    </section>
  )
}

