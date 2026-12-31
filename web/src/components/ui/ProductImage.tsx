import { useEffect, useState } from 'react'

export function ProductImage({ src, alt, className = '', eager = false }: {
  src: string
  alt: string
  className?: string
  eager?: boolean
}) {
  const [failed, setFailed] = useState(false)
  useEffect(() => setFailed(false), [src])
  return (
    <img
      className={className}
      src={failed || !src ? '/beer-placeholder.svg' : src}
      alt={alt}
      loading={eager ? 'eager' : 'lazy'}
      onError={() => setFailed(true)}
    />
  )
}
