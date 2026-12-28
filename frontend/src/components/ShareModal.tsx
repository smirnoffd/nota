import { useEffect, useState } from 'react'
import { Check, Copy, Link2, Trash2, X } from 'lucide-react'
import { api } from '../api'
import type { PageSummary, Share } from '../types'

type ShareModalProps = {
  page: PageSummary
  onClose: () => void
}

export default function ShareModal({ page, onClose }: ShareModalProps) {
  const [shares, setShares] = useState<Share[]>([])
  const [permission, setPermission] = useState<'read' | 'write'>('read')
  const [link, setLink] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [copied, setCopied] = useState(false)

  const load = async () => {
    try {
      setShares(await api.shares(page.id))
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось загрузить ссылки')
    }
  }

  useEffect(() => { void load() }, [page.id])

  const create = async () => {
    setBusy(true)
    setError('')
    try {
      const share = await api.createShare(page.id, permission)
      setLink(`${window.location.origin}/s/${share.token}`)
      await load()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось создать ссылку')
    } finally {
      setBusy(false)
    }
  }

  const revoke = async (token: string) => {
    setBusy(true)
    setError('')
    try {
      await api.revokeShare(token)
      if (link.endsWith(token)) setLink('')
      await load()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось отозвать ссылку')
    } finally {
      setBusy(false)
    }
  }

  const copy = async () => {
    if (!link) return
    await navigator.clipboard.writeText(link)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={onClose}>
      <div className="max-h-[90dvh] w-full max-w-lg overflow-y-auto rounded-xl border border-line bg-white shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <div className="flex items-center gap-2"><Link2 size={19} className="text-neutral-400" /><h2 className="text-lg font-semibold">Доступ по ссылке</h2></div>
          <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={19} /></button>
        </div>
        <div className="p-5">
          <p className="truncate text-sm font-medium text-neutral-700">{page.title}</p>
          <p className="mt-1 text-xs leading-5 text-neutral-400">{page.is_folder ? 'Доступ только к этой папке и её вложенным элементам. Соседние папки и страницы закрыты.' : 'Доступ только к этой странице. Другие страницы и структура папок закрыты.'}</p>
          <label className="mt-5 block text-xs font-medium text-neutral-600">Права доступа
            <select value={permission} onChange={(event) => setPermission(event.target.value as 'read' | 'write')} className="mt-2 h-10 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none focus:border-neutral-400">
              <option value="read">Только чтение</option>
              <option value="write">Чтение и запись</option>
            </select>
          </label>
          <button type="button" disabled={busy} onClick={() => void create()} className="mt-3 flex h-10 w-full items-center justify-center rounded-lg bg-neutral-900 text-sm font-medium text-white hover:bg-neutral-700 disabled:opacity-50">Создать ссылку</button>
          {link && <div className="mt-4">
            <label className="text-xs font-medium text-neutral-600">Ссылка для открывания
              <div className="mt-2 flex gap-2">
                <input readOnly value={link} onFocus={(event) => event.target.select()} className="h-10 min-w-0 flex-1 rounded-lg border border-line bg-neutral-50 px-3 text-xs outline-none" />
                <button type="button" onClick={() => void copy()} className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg border border-line text-neutral-500 hover:bg-neutral-100" aria-label="Скопировать ссылку">{copied ? <Check size={16} /> : <Copy size={16} />}</button>
              </div>
            </label>
          </div>}
          {error && <div className="mt-4 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600">{error}</div>}
          {shares.length > 0 && <div className="mt-6">
            <h3 className="text-xs font-semibold text-neutral-600">Активные ссылки</h3>
            <div className="mt-2 space-y-2">
              {shares.map((share) => <div key={share.token} className="flex items-center gap-2 rounded-lg border border-line px-3 py-2">
                <button type="button" onClick={() => setLink(`${window.location.origin}/s/${share.token}`)} className="min-w-0 flex-1 truncate text-left text-xs text-neutral-500 hover:text-neutral-900">/s/{share.token}</button>
                <span className="text-[11px] text-neutral-400">{share.permission === 'read' ? 'чтение' : 'чтение/запись'}</span>
                <button type="button" disabled={busy} onClick={() => void revoke(share.token)} className="rounded p-1 text-neutral-400 hover:bg-red-50 hover:text-red-600" aria-label="Отозвать ссылку"><Trash2 size={15} /></button>
              </div>)}
            </div>
          </div>}
        </div>
      </div>
    </div>
  )
}
