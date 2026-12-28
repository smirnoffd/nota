import { galleryCovers } from '../assetData'
import type { PageSummary } from '../types'

export default function FolderCover({ page }: { page: Pick<PageSummary, 'cover_type' | 'cover_value'> }) {
  if (page.cover_type === 'gallery') {
    const cover = galleryCovers.find((item) => item.id === page.cover_value) || galleryCovers[0]
    return (
      <div className="absolute inset-0" style={{ background: cover.gradient }}>
        <svg className="absolute inset-0 h-full w-full opacity-25" viewBox="0 0 1500 220" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
          <circle cx="1260" cy="35" r="180" fill="white" />
          <circle cx="180" cy="210" r="150" fill="white" />
          <path d="M0 180C260 70 420 260 700 135s480-40 800 45v40H0Z" fill="white" />
        </svg>
        <div className="absolute inset-0 bg-black/20" />
      </div>
    )
  }
  if (page.cover_type === 'upload' || page.cover_type === 'url') {
    return (
      <>
        <img src={page.cover_value} alt="" loading="lazy" referrerPolicy="no-referrer" className="absolute inset-0 h-full w-full object-cover" />
        <div className="absolute inset-0 bg-black/25" />
      </>
    )
  }
  return null
}
