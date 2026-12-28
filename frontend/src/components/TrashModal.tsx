import { createPortal } from 'react-dom'
import { Loader2, RotateCcw, Trash2, X } from 'lucide-react'
import type { PageSummary } from '../types'
import FolderIcon from './FolderIcon'

type TrashModalProps = {
  items: PageSummary[]
  loading: boolean
  busy: boolean
  onClose: () => void
  onRestore: (id: number) => void
  onDelete: (page: PageSummary) => void
}

export default function TrashModal({ items, loading, busy, onClose, onRestore, onDelete }: TrashModalProps) {
  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={onClose}>
      <div role="dialog" aria-modal="true" className="flex max-h-[85dvh] w-full max-w-xl flex-col overflow-hidden rounded-xl border border-line bg-white shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <div className="flex items-center gap-2"><Trash2 size={19} className="text-neutral-400" /><h2 className="text-lg font-semibold">Корзина</h2></div>
          <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={19} /></button>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto p-4">
          <p className="mb-4 text-xs leading-5 text-neutral-400">Удалённые страницы и папки можно восстановить. Содержимое папки перемещается вместе с ней.</p>
          {loading ? (
            <div className="flex justify-center py-12"><Loader2 size={22} className="animate-spin text-neutral-400" /></div>
          ) : items.length === 0 ? (
            <div className="rounded-lg border border-dashed border-line px-6 py-12 text-center text-sm text-neutral-400">Корзина пуста</div>
          ) : (
            <div className="space-y-2">
              {items.map((item) => (
                <div key={item.id} className="flex items-center gap-3 rounded-lg border border-line px-3 py-3">
                  <FolderIcon page={item} size={18} className="shrink-0 text-neutral-400" />
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-sm font-medium text-neutral-700">{item.title}</div>
                    <div className="mt-0.5 text-[11px] text-neutral-400">{item.is_folder ? 'Папка' : 'Страница'}</div>
                  </div>
                  <button type="button" disabled={busy} onClick={() => onRestore(item.id)} className="flex h-8 items-center gap-1.5 rounded-lg px-2.5 text-xs text-neutral-500 hover:bg-neutral-100 hover:text-neutral-900 disabled:opacity-50"><RotateCcw size={14} />Восстановить</button>
                  <button type="button" disabled={busy} onClick={() => onDelete(item)} className="flex h-8 w-8 items-center justify-center rounded-lg text-neutral-400 hover:bg-red-50 hover:text-red-600 disabled:opacity-50" aria-label="Удалить навсегда"><Trash2 size={15} /></button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>,
    document.body,
  )
}
