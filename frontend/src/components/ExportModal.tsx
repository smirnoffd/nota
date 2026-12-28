import { useState } from 'react'
import { Download, FileText, X } from 'lucide-react'
import type { Page } from '../types'

type ExportModalProps = {
  page: Page
  onClose: () => void
  onExport: (format: 'docx' | 'pdf' | 'md') => Promise<void>
}

export default function ExportModal({ page, onClose, onExport }: ExportModalProps) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const exportFile = async (format: 'docx' | 'pdf' | 'md') => {
    setBusy(true)
    setError('')
    try {
      await onExport(format)
      onClose()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось экспортировать документ')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={onClose}>
      <div className="max-h-[90dvh] w-full max-w-md overflow-y-auto rounded-xl border border-line bg-white shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <div className="flex items-center gap-2"><Download size={19} className="text-neutral-400" /><h2 className="text-lg font-semibold">Экспорт страницы</h2></div>
          <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={19} /></button>
        </div>
        <div className="p-5">
          <p className="mb-4 truncate text-sm text-neutral-500">{page.title}</p>
          <div className="grid gap-2">
            <button type="button" disabled={busy} onClick={() => void exportFile('docx')} className="flex items-center gap-3 rounded-lg border border-line px-4 py-3 text-left hover:bg-neutral-50 disabled:opacity-50"><FileText size={19} className="text-neutral-400" /><span><span className="block text-sm font-medium">DOCX</span><span className="mt-0.5 block text-xs text-neutral-400">Word-документ с форматированием</span></span></button>
            <button type="button" disabled={busy} onClick={() => void exportFile('pdf')} className="flex items-center gap-3 rounded-lg border border-line px-4 py-3 text-left hover:bg-neutral-50 disabled:opacity-50"><FileText size={19} className="text-neutral-400" /><span><span className="block text-sm font-medium">PDF</span><span className="mt-0.5 block text-xs text-neutral-400">Документ с кириллицей и переносом строк</span></span></button>
            <button type="button" disabled={busy} onClick={() => void exportFile('md')} className="flex items-center gap-3 rounded-lg border border-line px-4 py-3 text-left hover:bg-neutral-50 disabled:opacity-50"><FileText size={19} className="text-neutral-400" /><span><span className="block text-sm font-medium">Markdown</span><span className="mt-0.5 block text-xs text-neutral-400">MD с HTML для выравнивания</span></span></button>
          </div>
          <p className="mt-4 text-xs leading-5 text-neutral-400">В MD выравнивание сохраняется через HTML: <code>align</code> и <code>text-align</code>.</p>
          {error && <div className="mt-4 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600">{error}</div>}
          <div className="mt-6 flex justify-end"><button type="button" onClick={onClose} className="rounded-lg px-4 py-2 text-sm text-neutral-500 hover:bg-neutral-100">Отмена</button></div>
        </div>
      </div>
    </div>
  )
}
