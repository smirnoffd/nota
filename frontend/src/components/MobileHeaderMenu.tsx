import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { Download, Folder, MoreHorizontal, Share2, Trash2, Upload } from 'lucide-react'
import type { PageSummary } from '../types'

type MobileHeaderMenuProps = {
  page: PageSummary | null
  onShare: () => void
  onExport: () => void
  onImport: () => void
  onMove: () => void
  onDelete: () => void
}

export default function MobileHeaderMenu({ page, onShare, onExport, onImport, onMove, onDelete }: MobileHeaderMenuProps) {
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
    document.addEventListener('mousedown', handleOutside)
    document.addEventListener('keydown', handleKey)
    return () => {
      document.removeEventListener('mousedown', handleOutside)
      document.removeEventListener('keydown', handleKey)
    }
  }, [open])

  const toggle = () => {
    if (!open && buttonRef.current) {
      const rect = buttonRef.current.getBoundingClientRect()
      const width = 200
      const height = 224
      setPosition({
        left: Math.max(8, window.innerWidth - width - 8),
        top: rect.bottom + height + 8 > window.innerHeight ? Math.max(8, rect.top - height - 4) : rect.bottom + 4,
      })
    }
    setOpen((current) => !current)
  }

  const choose = (action: () => void) => {
    setOpen(false)
    action()
  }

  const itemClass = 'flex min-h-11 w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-sm text-neutral-600 hover:bg-neutral-100'

  return (
    <>
      <button ref={buttonRef} type="button" aria-label="Действия со страницей" aria-expanded={open} onClick={toggle} className="flex h-11 w-11 items-center justify-center rounded-lg text-neutral-500 hover:bg-neutral-100">
        <MoreHorizontal size={20} />
      </button>
      {open && createPortal(
        <div ref={menuRef} role="menu" style={{ left: position.left, top: position.top }} className="fixed z-40 w-52 rounded-xl border border-line bg-white p-2 shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
          {page && <button type="button" role="menuitem" onClick={() => choose(onShare)} className={itemClass}><Share2 size={17} />Открыть доступ</button>}
          {page && !page.is_folder && <button type="button" role="menuitem" onClick={() => choose(onExport)} className={itemClass}><Download size={17} />Экспорт</button>}
          <button type="button" role="menuitem" onClick={() => choose(onImport)} className={itemClass}><Upload size={17} />Импорт</button>
          {page && <button type="button" role="menuitem" onClick={() => choose(onMove)} className={itemClass}><Folder size={17} />Переместить</button>}
          {page && <div className="my-1 h-px bg-line" />}
          {page && <button type="button" role="menuitem" onClick={() => choose(onDelete)} className={`${itemClass} text-red-600 hover:bg-red-50`}><Trash2 size={17} />Удалить в корзину</button>}
        </div>,
        document.body,
      )}
    </>
  )
}
