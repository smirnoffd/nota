import { useEffect } from 'react'
import { createPortal } from 'react-dom'
import { AlertTriangle, X } from 'lucide-react'

type ConfirmModalProps = {
  title: string
  description: string
  confirmLabel: string
  busy?: boolean
  onConfirm: () => void
  onClose: () => void
}

export default function ConfirmModal({ title, description, confirmLabel, busy = false, onConfirm, onClose }: ConfirmModalProps) {
  useEffect(() => {
    const handleKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !busy) onClose()
    }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [busy, onClose])

  return createPortal(
    <div className="fixed inset-0 z-[70] flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={() => { if (!busy) onClose() }}>
      <div role="dialog" aria-modal="true" aria-labelledby="confirm-title" className="max-h-[90dvh] w-full max-w-md overflow-y-auto rounded-xl border border-line bg-white p-6 shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-start justify-between gap-4">
          <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-red-50 text-red-600"><AlertTriangle size={20} /></div>
          <button type="button" onClick={onClose} disabled={busy} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={18} /></button>
        </div>
        <h2 id="confirm-title" className="mt-4 text-lg font-semibold text-neutral-900">{title}</h2>
        <p className="mt-2 text-sm leading-6 text-neutral-500">{description}</p>
        <div className="mt-6 flex justify-end gap-2">
          <button type="button" autoFocus onClick={onClose} disabled={busy} className="rounded-lg px-4 py-2 text-sm text-neutral-500 hover:bg-neutral-100 disabled:opacity-50">Отмена</button>
          <button type="button" onClick={onConfirm} disabled={busy} className="rounded-lg bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-50">{confirmLabel}</button>
        </div>
      </div>
    </div>,
    document.body,
  )
}
