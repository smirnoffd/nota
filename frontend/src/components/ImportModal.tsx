import { useState } from 'react'
import type { FormEvent } from 'react'
import { FileUp, Upload, X } from 'lucide-react'
import { api } from '../api'
import type { Page, PageSummary } from '../types'

type ImportModalProps = {
  folders: PageSummary[]
  defaultParentId: number | null
  onClose: () => void
  onImported: (page: Page) => Promise<void>
}

export default function ImportModal({ folders, defaultParentId, onClose, onImported }: ImportModalProps) {
  const [file, setFile] = useState<File | null>(null)
  const [parentId, setParentId] = useState(defaultParentId?.toString() ?? '')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!file) {
      setError('Выберите DOCX, PDF, MD или HTML-файл')
      return
    }
    if (file.size === 0) {
      setError('Выбранный файл пуст. Проверьте файл и попробуйте снова.')
      return
    }
    setBusy(true)
    setError('')
    try {
      const page = await api.importDocument(file, parentId ? Number(parentId) : null)
      await onImported(page)
      onClose()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось импортировать документ')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={onClose}>
      <form onSubmit={submit} className="max-h-[90dvh] w-full max-w-lg overflow-y-auto rounded-xl border border-line bg-white shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <div className="flex items-center gap-2"><FileUp size={19} className="text-neutral-400" /><h2 className="text-lg font-semibold">Импорт документа</h2></div>
          <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={19} /></button>
        </div>
        <div className="p-5">
          <label className="flex cursor-pointer flex-col items-center rounded-xl border border-dashed border-neutral-300 px-5 py-8 text-center hover:bg-neutral-50">
            <Upload size={26} className="mb-3 text-neutral-400" />
            <span className="text-sm font-medium text-neutral-700">Выберите файл</span>
            <span className="mt-1 text-xs text-neutral-400">DOCX, PDF, MD, Markdown, HTML · до 25 MB</span>
            <input type="file" accept=".docx,.pdf,.md,.markdown,.html,.htm" onChange={(event) => setFile(event.target.files?.[0] || null)} className="mt-4 text-xs" />
          </label>
          {file && <div className="mt-3 rounded-lg bg-neutral-50 px-3 py-2 text-xs text-neutral-600">{file.name} · {(file.size / 1024 / 1024).toFixed(2)} MB</div>}
          <label className="mt-5 block text-xs font-medium text-neutral-600">Папка для импорта
            <select value={parentId} onChange={(event) => setParentId(event.target.value)} className="mt-2 h-10 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none focus:border-neutral-400">
              <option value="">Корень — без родительской папки</option>
              {folders.map((folder) => <option key={folder.id} value={folder.id}>{folder.title}</option>)}
            </select>
          </label>
          <div className="mt-4 rounded-lg bg-neutral-50 px-3 py-3 text-xs leading-5 text-neutral-500">
            DOCX сохраняет базовую структуру и форматирование. PDF импортирует извлекаемый текст.
            <br />В MD выравнивание можно задать через HTML: <code>&lt;p align="center"&gt;</code> или <code>style="text-align: center"</code>.
          </div>
          {error && <div className="mt-4 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600">{error}</div>}
          <div className="mt-6 flex justify-end gap-2">
            <button type="button" onClick={onClose} className="rounded-lg px-4 py-2 text-sm text-neutral-500 hover:bg-neutral-100">Отмена</button>
            <button type="submit" disabled={busy || !file} className="rounded-lg bg-neutral-900 px-4 py-2 text-sm font-medium text-white hover:bg-neutral-700 disabled:opacity-50">{busy ? 'Импортируем…' : 'Импортировать'}</button>
          </div>
        </div>
      </form>
    </div>
  )
}
