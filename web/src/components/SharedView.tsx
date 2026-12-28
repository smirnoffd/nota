import { useCallback, useEffect, useState } from 'react'
import { Edit3, Eye, FileText, Loader2, Lock, Plus } from 'lucide-react'
import { api } from '../api'
import type { Page, SharedPayload, TiptapJSON } from '../types'
import DocumentEditor from './Editor'
import FolderIcon from './FolderIcon'
import FolderView from './FolderView'
import Logo from './Logo'

export default function SharedView({ token }: { token: string }) {
  const [payload, setPayload] = useState<SharedPayload | null>(null)
  const [selected, setSelected] = useState<Page | null>(null)
  const [titleDraft, setTitleDraft] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    const data = await api.shared(token)
    setPayload(data)
    setSelected(data.target)
    setTitleDraft(data.target.title)
  }, [token])

  useEffect(() => {
    setLoading(true)
    load()
      .catch((reason) => setError(reason instanceof Error ? reason.message : 'Ссылка недоступна'))
      .finally(() => setLoading(false))
  }, [load])

  const select = async (id: number) => {
    try {
      const page = await api.sharedPage(token, id)
      setSelected(page)
      setTitleDraft(page.title)
      setError('')
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Страница недоступна')
    }
  }

  const updateLocal = (updated: Page) => {
    setSelected((current) => current?.id === updated.id ? updated : current)
    setPayload((current) => current ? {
      ...current,
      target: current.target.id === updated.id ? updated : current.target,
      pages: current.pages.map((item) => item.id === updated.id ? { ...item, title: updated.title, updated_at: updated.updated_at } : item),
    } : current)
  }

  const saveContent = async (id: number, content: TiptapJSON) => {
    const updated = await api.sharedUpdate(token, id, { content })
    updateLocal(updated)
  }

  const saveTitle = async () => {
    if (!selected || payload?.permission !== 'write') return
    const nextTitle = titleDraft.trim()
    if (!nextTitle) {
      setError('Название не может быть пустым')
      setTitleDraft(selected.title)
      return
    }
    if (nextTitle === selected.title) return
    try {
      const updated = await api.sharedUpdate(token, selected.id, { title: nextTitle })
      updateLocal(updated)
      setTitleDraft(updated.title)
      setError('')
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось сохранить название')
    }
  }

  const create = async (parentId: number, isFolder: boolean) => {
    try {
      const created = await api.sharedCreate(token, parentId, isFolder ? 'Новая папка' : 'Новая страница', isFolder)
      await load()
      setSelected(created)
      setTitleDraft(created.title)
      setError('')
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось создать элемент')
    }
  }

  if (loading) return <div className="flex min-h-screen items-center justify-center bg-canvas"><Loader2 className="animate-spin text-neutral-400" /></div>
  if (!payload || !selected) return <div className="flex min-h-screen items-center justify-center bg-canvas px-4"><div className="max-w-md text-center"><Lock className="mx-auto mb-4 text-neutral-400" /><h1 className="text-xl font-semibold">Ссылка недоступна</h1><p className="mt-2 text-sm text-neutral-500">{error || 'Такой ссылки нет или она была отозвана'}</p></div></div>

  const readOnly = payload.permission === 'read'
  const children = payload.pages.filter((item) => item.parent_id === selected.id)

  return (
    <div className="flex h-screen overflow-hidden bg-canvas text-ink">
      <aside className="flex w-72 shrink-0 flex-col border-r border-line bg-canvas">
        <div className="flex h-16 items-center gap-2 border-b border-line px-5"><Logo size={32} /><div><div className="text-sm font-semibold">Nota</div><div className="text-[11px] text-neutral-400">Общий доступ</div></div></div>
        <div className="border-b border-line px-5 py-4">
          <span className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-[11px] ${readOnly ? 'bg-neutral-200 text-neutral-600' : 'bg-emerald-100 text-emerald-700'}`}>{readOnly ? <Eye size={13} /> : <Edit3 size={13} />}{readOnly ? 'Только чтение' : 'Чтение и запись'}</span>
          <p className="mt-3 text-xs leading-5 text-neutral-400">Показаны только элементы, доступные по этой ссылке</p>
        </div>
        <nav className="min-h-0 flex-1 overflow-y-auto p-2" aria-label="Доступные элементы">
          {payload.pages.map((item) => <button type="button" key={item.id} onClick={() => void select(item.id)} className={`flex w-full items-center gap-2 rounded-md px-3 py-2 text-left text-sm ${selected.id === item.id ? 'bg-neutral-200/70 text-neutral-900' : 'text-neutral-600 hover:bg-neutral-100'}`}><FolderIcon page={item} size={16} className="shrink-0 text-neutral-400" /><span className="truncate">{item.title}</span></button>)}
        </nav>
        <div className="flex items-center gap-2 border-t border-line px-5 py-4 text-xs text-neutral-400"><Lock size={14} /> Доступ ограничен этой областью</div>
      </aside>
      <main className="flex min-w-0 flex-1 flex-col bg-white">
        <header className="flex h-16 shrink-0 items-center justify-between border-b border-line px-5">
          <div className="flex items-center gap-2 text-sm text-neutral-500"><FileText size={16} /><span>Общий документ</span></div>
          <span className="text-xs text-neutral-400">UUID: {token.slice(0, 8)}…</span>
        </header>
        {selected.is_folder ? <section className="flex min-h-0 flex-1 flex-col">
          <div className="shrink-0 border-b border-line bg-white">
            <div className="mx-auto max-w-3xl px-6 pb-5 pt-7 sm:px-8">
              <div className="flex items-center gap-3"><FolderIcon page={selected} size={34} className="shrink-0 text-neutral-400" />{readOnly ? <h1 className="min-w-0 flex-1 truncate text-3xl font-semibold tracking-tight">{selected.title}</h1> : <input value={titleDraft} onChange={(event) => setTitleDraft(event.target.value)} onBlur={() => void saveTitle()} onKeyDown={(event) => { if (event.key === 'Enter') event.currentTarget.blur() }} className="min-w-0 flex-1 bg-transparent text-3xl font-semibold tracking-tight outline-none" />}</div>
              <div className="mt-3 flex items-center justify-between text-xs text-neutral-400"><span>Папка · элементов: {children.length}</span>{!readOnly && <div className="flex gap-1"><button type="button" onClick={() => void create(selected.id, false)} className="flex items-center gap-1 rounded-md px-2 py-1 hover:bg-neutral-100"><Plus size={14} /> Страница</button><button type="button" onClick={() => void create(selected.id, true)} className="flex items-center gap-1 rounded-md px-2 py-1 hover:bg-neutral-100"><Plus size={14} /> Подпапка</button></div>}</div>
            </div>
          </div>
          <FolderView items={children} readOnly={readOnly} onSelect={(id) => void select(id)} onCreatePage={() => void create(selected.id, false)} onCreateFolder={() => void create(selected.id, true)} />
        </section> : <section className="flex min-h-0 flex-1 flex-col">
          <div className="shrink-0 border-b border-line bg-white"><div className="mx-auto max-w-3xl px-6 pb-5 pt-7 sm:px-8">{readOnly ? <h1 className="text-3xl font-semibold tracking-tight">{selected.title}</h1> : <input value={titleDraft} onChange={(event) => setTitleDraft(event.target.value)} onBlur={() => void saveTitle()} onKeyDown={(event) => { if (event.key === 'Enter') event.currentTarget.blur() }} className="w-full bg-transparent text-3xl font-semibold tracking-tight outline-none" />}</div></div>
          <DocumentEditor key={selected.id} page={selected} readOnly={readOnly} onSave={saveContent} onContentChange={(id, content) => setSelected((current) => current?.id === id ? { ...current, content } : current)} />
        </section>}
      </main>
      {error && <div className="fixed bottom-5 left-1/2 z-60 max-w-lg -translate-x-1/2 rounded-lg bg-neutral-900 px-4 py-3 text-sm text-white shadow-lg">{error}</div>}
    </div>
  )
}
