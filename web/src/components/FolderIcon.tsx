import { FileText, Folder } from 'lucide-react'
import type { PageSummary } from '../types'
import GeneratedIcon from './GeneratedIcon'

type FolderIconProps = {
  page: Pick<PageSummary, 'is_folder' | 'icon_type' | 'icon_value'>
  size?: number
  className?: string
}

export default function FolderIcon({ page, size = 18, className = '' }: FolderIconProps) {
  if (!page.is_folder) return <FileText size={size} className={className} />
  if (page.icon_type === 'emoji') {
    return <span className={`inline-flex shrink-0 items-center justify-center leading-none ${className}`} style={{ width: size, height: size, fontSize: size * 0.82 }}>{page.icon_value}</span>
  }
  if (page.icon_type === 'generated') return <GeneratedIcon id={page.icon_value} size={size} className={className} />
  if (page.icon_type === 'upload' || page.icon_type === 'url') {
    return <img src={page.icon_value} alt="" loading="lazy" referrerPolicy="no-referrer" className={`shrink-0 rounded-md object-cover ${className}`} style={{ width: size, height: size }} />
  }
  return <Folder size={size} className={className} />
}
