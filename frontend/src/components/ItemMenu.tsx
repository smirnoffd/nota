import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { Copy, FolderInput, MoreHorizontal, Pencil, Share2, Trash2 } from 'lucide-react'
import type { PageSummary } from '../types'

export type ItemAction = 'copy' | 'share' | 'rename' | 'move' | 'delete'

type ItemMenuProps = {
  page: PageSummary
  onAction: (action: ItemAction, page: PageSummary) => void
}

export default function ItemMenu({ page, onAction }: ItemMenuProps) {
  const [open, setOpen] = useState(false)
  const [position, setPosition] = useState({ left: 0, top: 0 })
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const handleOutside = (event: MouseEvent) => {
      const target = event.target as Node
      if (!menuRef.current?.contains(target) && !buttonRef.current?.contains(target)) setOpen(false)
    }
    const handleKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false)
    }
    const handleResize = () => setOpen(false)
    document.addEventListener('mousedown', handleOutside)
    document.addEventListener('keydown', handleKey)
    window.addEventListener('resize', handleResize)
    return () => {
      document.removeEventListener('mousedown', handleOutside)
      document.removeEventListener('keydown', handleKey)
      window.removeEventListener('resize', handleResize)
    }
  }, [open])

  const toggle = () => {
    if (!open && buttonRef.current) {
      const rect = buttonRef.current.getBoundingClientRect()
      const width = 192
      const height = window.innerWidth < 768 ? 260 : 218
      const left = Math.max(8, Math.min(rect.left, window.innerWidth - width - 8))
      const top = rect.bottom + height + 8 > window.innerHeight ? Math.max(8, rect.top - height - 4) : rect.bottom + 4
      setPosition({ left, top })
    }
    setOpen((current) => !current)
  }

  const choose = (action: ItemAction) => {
    setOpen(false)
    onAction(action, page)
  }

  const itemClass = 'flex min-h-11 w-full items-center gap-2 rounded-md px-3 py-2.5 text-left text-sm text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900 md:min-h-0 md:py-2 md:text-xs'

  return (
    <>
      <button ref={buttonRef} type="button" title="Действия" aria-label="Действия" aria-expanded={open} onClick={toggle} className="flex h-11 w-11 items-center justify-center rounded text-neutral-400 hover:bg-white hover:text-neutral-800 md:h-6 md:w-6">
        <MoreHorizontal size={15} />
      </button>
      {open && createPortal(
        <div ref={menuRef} role="menu" style={{ left: position.left, top: position.top }} className="fixed z-40 w-48 rounded-lg border border-line bg-white p-1.5 shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
          <button type="button" role="menuitem" onClick={() => choose('copy')} className={itemClass}><Copy size={14} />Создать копию</button>
          <button type="button" role="menuitem" onClick={() => choose('share')} className={itemClass}><Share2 size={14} />Открыть доступ</button>
          <button type="button" role="menuitem" onClick={() => choose('rename')} className={itemClass}><Pencil size={14} />Переименовать</button>
          <button type="button" role="menuitem" onClick={() => choose('move')} className={itemClass}><FolderInput size={14} />Переместить</button>
          <div className="my-1 h-px bg-line" />
          <button type="button" role="menuitem" onClick={() => choose('delete')} className={`${itemClass} text-red-600 hover:bg-red-50 hover:text-red-700`}><Trash2 size={14} />Удалить в корзину</button>
        </div>,
        document.body,
      )}
    </>
  )
}
