import type { ReactNode } from 'react'

const shapes: Record<string, ReactNode> = {
  'geo-circle': <circle cx="32" cy="32" r="20" />,
  'geo-square': <rect x="13" y="13" width="38" height="38" rx="3" />,
  'geo-triangle': <path d="M32 10 55 51H9L32 10Z" />,
  'geo-diamond': <path d="m32 8 24 24-24 24L8 32 32 8Z" />,
  'geo-hexagon': <path d="m32 8 21 12v24L32 56 11 44V20L32 8Z" />,
  'geo-arrow': <path d="M10 32h42M38 16l16 16-16 16" />,
  'nature-leaf': <><path d="M14 48C14 25 29 12 51 13c1 22-14 36-37 35Z" /><path d="m18 43 27-25" /></>,
  'nature-mountain': <><path d="m7 50 17-30 10 17 8-12 15 25H7Z" /><circle cx="47" cy="15" r="5" /></>,
  'nature-sun': <><circle cx="32" cy="32" r="11" /><path d="M32 7v8M32 49v8M7 32h8M49 32h8M14 14l6 6M44 44l6 6M50 14l-6 6M20 44l-6 6" /></>,
  'nature-wave': <><path d="M7 23c8-9 15-9 23 0s15 9 27 0M7 39c8-9 15-9 23 0s15 9 27 0" /></>,
  'tech-code': <path d="m22 17-13 15 13 15M42 17l13 15-13 15M37 10 27 54" />,
  'tech-cloud': <path d="M18 47h30a10 10 0 0 0 1-20 15 15 0 0 0-28-5 12 12 0 0 0-3 25Z" />,
  'tech-shield': <><path d="M32 8 52 16v14c0 13-8 22-20 27C20 52 12 43 12 30V16L32 8Z" /><path d="m22 32 7 7 14-15" /></>,
  'tech-bolt': <path d="M36 6 14 36h16l-3 22 24-32H35l1-20Z" />,
  'abstract-rings': <><circle cx="32" cy="32" r="23" /><circle cx="32" cy="32" r="13" /><circle cx="32" cy="32" r="4" /></>,
  'abstract-grid': <><rect x="10" y="10" width="44" height="44" rx="4" /><path d="M10 25h44M10 40h44M25 10v44M40 10v44" /></>,
}

export default function GeneratedIcon({ id, size = 24, className = '' }: { id: string; size?: number; className?: string }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" className={className} aria-hidden="true">
      {shapes[id] || shapes['geo-circle']}
    </svg>
  )
}
