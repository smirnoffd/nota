import { useState } from 'react'
import type { FormEvent } from 'react'
import { createPortal } from 'react-dom'
import { X } from 'lucide-react'
import { api } from '../api'
import type { Page, PageSummary } from '../types'

type RenameModalProps = {
  page: PageSummary
  onClose: () => void
  onSaved: (page: Page) => void
}

export default function RenameModal({ page, onClose, onSaved }: RenameModalProps) {
  const [title, setTitle] = useState(page.title)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const save = async (event: FormEvent) => {
    event.preventDefault()
    const nextTitle = title.trim()
    if (!nextTitle) {
      setError('Название не может быть пустым')
      return
    }
    setBusy(true)
    setError('')
    try {
      const updated = await api.updatePage(page.id, { title: nextTitle })
      onSaved(updated)
      onClose()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось переименовать')
    } finally {
      setBusy(false)
    }
  }

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={onClose}>
      <div role="dialog" aria-modal="true" className="max-h-[90dvh] w-full max-w-md overflow-y-auto rounded-xl border border-line bg-white p-6 shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-start justify-between gap-4">
          <div>
            <h2 className="text-lg font-semibold">Переименовать {page.is_folder ? 'папку' : 'страницу'}</h2>
            <p className="mt-1 text-sm text-neutral-400">Введите новое название</p>
          </div>
          <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={18} /></button>
        </div>
        <form onSubmit={(event) => void save(event)}>
          <label className="mt-6 block text-xs font-medium text-neutral-600">Название
            <input autoFocus value={title} onChange={(event) => setTitle(event.target.value)} className="mt-2 h-10 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none focus:border-neutral-400" />
          </label>
          {error && <div className="mt-4 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600">{error}</div>}
          <div className="mt-6 flex justify-end gap-2">
            <button type="button" onClick={onClose} disabled={busy} className="rounded-lg px-4 py-2 text-sm text-neutral-500 hover:bg-neutral-100">Отмена</button>
            <button type="submit" disabled={busy} className="rounded-lg bg-neutral-900 px-4 py-2 text-sm font-medium text-white hover:bg-neutral-700 disabled:opacity-50">Сохранить</button>
          </div>
        </form>
      </div>
    </div>,
    document.body,
  )
}
