import { useCallback, useEffect, useMemo, useState } from 'react'
import type { FormEvent } from 'react'
import { ChevronRight, Download, FileText, Folder, FolderPlus, Image, Loader2, Menu, Plus, Search, Share2, Smile, Trash2, Upload, X } from 'lucide-react'
import { api } from './api'
import type { AssetSelection } from './assetData'
import AssetPickerModal from './components/AssetPickerModal'
import ConfirmModal from './components/ConfirmModal'
import DocumentEditor from './components/Editor'
import ExportModal from './components/ExportModal'
import FolderCover from './components/FolderCover'
import FolderIcon from './components/FolderIcon'
import FolderView from './components/FolderView'
import ImportModal from './components/ImportModal'
import type { ItemAction } from './components/ItemMenu'
import Logo from './components/Logo'
import MobileHeaderMenu from './components/MobileHeaderMenu'
import MoveModal from './components/MoveModal'
import RenameModal from './components/RenameModal'
import SearchModal from './components/SearchModal'
import SharedView from './components/SharedView'
import ShareModal from './components/ShareModal'
import Sidebar from './components/Sidebar'
import TrashModal from './components/TrashModal'
import type { Page, PageSummary, TiptapJSON, User } from './types'

function Login({ onLogin }: { onLogin: (username: string, password: string) => Promise<void> }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!username.trim() || !password) {
      setError('Введите логин и пароль')
      return
    }
    setSubmitting(true)
    setError('')
    try {
      await onLogin(username, password)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось войти')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-screen items-start justify-center bg-canvas px-4 pt-24">
      <div className="w-full max-w-sm">
        <div className="mb-8 text-center">
          <div className="mx-auto mb-4 w-fit"><Logo size={44} /></div>
          <h1 className="text-2xl font-semibold tracking-tight">Добро пожаловать</h1>
          <p className="mt-2 text-sm text-neutral-500">Войдите в свою базу знаний</p>
        </div>
        <form onSubmit={submit} className="rounded-xl border border-line bg-white p-6 shadow-sm">
          <label className="block text-xs font-medium text-neutral-600">Логин
            <input value={username} onChange={(event) => setUsername(event.target.value)} autoComplete="username" placeholder="Введите логин" className="mt-2 h-10 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none transition focus:border-neutral-400 focus:ring-2 focus:ring-neutral-100" />
          </label>
          <label className="mt-5 block text-xs font-medium text-neutral-600">Пароль
            <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} autoComplete="current-password" placeholder="Введите пароль" className="mt-2 h-10 w-full rounded-lg border border-line bg-white px-3 text-sm outline-none transition focus:border-neutral-400 focus:ring-2 focus:ring-neutral-100" />
          </label>
          {error && <div className="mt-4 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600">{error}</div>}
          <button type="submit" disabled={submitting} className="mt-6 flex h-10 w-full items-center justify-center gap-2 rounded-lg bg-neutral-900 text-sm font-medium text-white transition hover:bg-neutral-700 disabled:cursor-wait">
            {submitting && <Loader2 size={15} className="animate-spin" />}
            Войти
          </button>
        </form>
      </div>
    </div>
  )
}

function formatDate(value: string) {
  const date = new Date(value.includes('T') ? value : `${value.replace(' ', 'T')}Z`)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('ru-RU', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
}

export default function App() {
  const sharedMatch = window.location.pathname.match(/^\/s\/([0-9a-fA-F-]{36})\/?$/)
  if (sharedMatch) return <SharedView token={sharedMatch[1]} />
  return <WorkspaceApp />
}

function WorkspaceApp() {
  const [user, setUser] = useState<User | null>(null)
  const [authLoading, setAuthLoading] = useState(true)
  const [workspaceLoading, setWorkspaceLoading] = useState(false)
  const [pages, setPages] = useState<PageSummary[]>([])
  const [selected, setSelected] = useState<Page | null>(null)
  const [titleDraft, setTitleDraft] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [searchOpen, setSearchOpen] = useState(false)
  const [iconPickerOpen, setIconPickerOpen] = useState(false)
  const [coverPickerOpen, setCoverPickerOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [exportOpen, setExportOpen] = useState(false)
  const [shareItem, setShareItem] = useState<PageSummary | null>(null)
  const [renameItem, setRenameItem] = useState<PageSummary | null>(null)
  const [moveItem, setMoveItem] = useState<PageSummary | null>(null)
  const [deleteItem, setDeleteItem] = useState<PageSummary | null>(null)
  const [trashOpen, setTrashOpen] = useState(false)
  const [trashed, setTrashed] = useState<PageSummary[]>([])
  const [trashLoading, setTrashLoading] = useState(false)
  const [permanentDeleteItem, setPermanentDeleteItem] = useState<PageSummary | null>(null)

  const refreshPages = useCallback(async () => {
    const items = await api.pages()
    setPages(items)
    return items
  }, [])

  const refreshTrash = useCallback(async () => {
    const items = await api.trash()
    setTrashed(items)
    return items
  }, [])

  const selectPage = useCallback(async (id: number) => {
    const item = await api.page(id)
    setSelected(item)
    setTitleDraft(item.title)
  }, [])

  const initializeWorkspace = useCallback(async () => {
    setWorkspaceLoading(true)
    setError('')
    try {
      const items = await api.pages()
      setPages(items)
      if (items.length > 0) await selectPage(items[0].id)
      else setSelected(null)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось загрузить страницы')
    } finally {
      setWorkspaceLoading(false)
    }
  }, [selectPage])

  useEffect(() => {
    api.me()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setAuthLoading(false))
  }, [])

  useEffect(() => {
    if (user) void initializeWorkspace()
    else {
      setPages([])
      setSelected(null)
      setTrashed([])
      setTrashOpen(false)
      setSidebarOpen(false)
    }
  }, [user, initializeWorkspace])

  useEffect(() => {
    setTitleDraft(selected?.title ?? '')
  }, [selected?.id, selected?.title])

  useEffect(() => {
    if (!user) return
    const handleShortcut = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        setSearchOpen(true)
      }
    }
    window.addEventListener('keydown', handleShortcut)
    return () => window.removeEventListener('keydown', handleShortcut)
  }, [user])

  const handleLogin = async (username: string, password: string) => {
    const loggedIn = await api.login(username, password)
    setUser(loggedIn)
  }

  const handleLogout = async () => {
    try {
      await api.logout()
    } finally {
      setUser(null)
      setSelected(null)
      setPages([])
      setTrashed([])
      setTrashOpen(false)
      setSidebarOpen(false)
    }
  }

  const handleSelect = async (id: number) => {
    setSidebarOpen(false)
    try {
      await selectPage(id)
      setError('')
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось открыть страницу')
    }
  }

  const handleCreate = async (parentId: number | null) => {
    setSidebarOpen(false)
    setBusy(true)
    setError('')
    try {
      const created = await api.createPage('Новая страница', parentId)
      await refreshPages()
      await selectPage(created.id)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось создать страницу')
    } finally {
      setBusy(false)
    }
  }

  const handleCreateFolder = async (parentId: number | null) => {
    setSidebarOpen(false)
    setBusy(true)
    setError('')
    try {
      const created = await api.createFolder('Новая папка', parentId)
      await refreshPages()
      await selectPage(created.id)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось создать папку')
    } finally {
      setBusy(false)
    }
  }

  const handleImported = async (page: Page) => {
    await refreshPages()
    await selectPage(page.id)
  }

  const handleContentChange = useCallback((id: number, content: TiptapJSON) => {
    setSelected((current) => current?.id === id ? { ...current, content } : current)
  }, [])

  const handleExport = async (format: 'docx' | 'pdf' | 'md') => {
    if (!selected || selected.is_folder) throw new Error('Страница не выбрана')
    await api.updatePage(selected.id, { content: selected.content })
    await api.exportPage(selected.id, format, selected.title)
  }

  const saveContent = useCallback(async (id: number, content: TiptapJSON) => {
    const updated = await api.updatePage(id, { content })
    setSelected((current) => current?.id === id ? { ...current, content: updated.content, updated_at: updated.updated_at } : current)
    setPages((current) => current.map((item) => item.id === id ? { ...item, updated_at: updated.updated_at } : item))
  }, [])

  const saveTitle = async () => {
    if (!selected) return
    const nextTitle = titleDraft.trim()
    if (!nextTitle) {
      setError('Название не может быть пустым')
      setTitleDraft(selected.title)
      return
    }
    if (nextTitle === selected.title) return
    try {
      const updated = await api.updatePage(selected.id, { title: nextTitle })
      setSelected((current) => current?.id === selected.id ? { ...current, title: updated.title, updated_at: updated.updated_at } : current)
      setPages((current) => current.map((item) => item.id === selected.id ? { ...item, title: updated.title, updated_at: updated.updated_at } : item))
      setTitleDraft(updated.title)
      setError('')
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось переименовать страницу')
    }
  }

  const saveFolderVisuals = async (changes: { icon_type?: string; icon_value?: string; cover_type?: string; cover_value?: string }) => {
    if (!selected) throw new Error('Папка не выбрана')
    const updated = await api.updatePage(selected.id, changes)
    setSelected((current) => current?.id === selected.id ? { ...current, icon_type: updated.icon_type, icon_value: updated.icon_value, cover_type: updated.cover_type, cover_value: updated.cover_value, updated_at: updated.updated_at } : current)
    setPages((current) => current.map((item) => item.id === selected.id ? { ...item, icon_type: updated.icon_type, icon_value: updated.icon_value, cover_type: updated.cover_type, cover_value: updated.cover_value, updated_at: updated.updated_at } : item))
  }

  const handleCopy = async (item: PageSummary) => {
    setBusy(true)
    setError('')
    try {
      const created = await api.copyPage(item.id)
      await refreshPages()
      await selectPage(created.id)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось создать копию')
    } finally {
      setBusy(false)
    }
  }

  const handleItemAction = (action: ItemAction, item: PageSummary) => {
    setSidebarOpen(false)
    if (action === 'copy') void handleCopy(item)
    if (action === 'share') setShareItem(item)
    if (action === 'rename') setRenameItem(item)
    if (action === 'move') setMoveItem(item)
    if (action === 'delete') setDeleteItem(item)
  }

  const handleRenamed = (updated: Page) => {
    setPages((current) => current.map((item) => item.id === updated.id ? { ...item, title: updated.title, updated_at: updated.updated_at } : item))
    setSelected((current) => current?.id === updated.id ? { ...current, title: updated.title, updated_at: updated.updated_at } : current)
    if (selected?.id === updated.id) setTitleDraft(updated.title)
    setError('')
  }

  const handleMoved = (updated: Page) => {
    setPages((current) => current.map((item) => item.id === updated.id ? { ...item, parent_id: updated.parent_id, updated_at: updated.updated_at } : item))
    setSelected((current) => current?.id === updated.id ? { ...current, parent_id: updated.parent_id, updated_at: updated.updated_at } : current)
    void refreshPages().catch((reason) => setError(reason instanceof Error ? reason.message : 'Не удалось обновить структуру'))
    setError('')
  }

  const handleTrashOpen = async () => {
    setSidebarOpen(false)
    setTrashOpen(true)
    setTrashLoading(true)
    setError('')
    try {
      await refreshTrash()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось открыть корзину')
    } finally {
      setTrashLoading(false)
    }
  }

  const handleRestore = async (id: number) => {
    setBusy(true)
    setError('')
    try {
      await api.restorePage(id)
      await Promise.all([refreshPages(), refreshTrash()])
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось восстановить элемент')
    } finally {
      setBusy(false)
    }
  }

  const handleDeleteConfirm = async () => {
    if (!deleteItem) return
    const item = deleteItem
    setBusy(true)
    setError('')
    try {
      await api.trashPage(item.id)
      const items = await refreshPages()
      if (selected && !items.some((page) => page.id === selected.id)) {
        if (items.length > 0) await selectPage(items[0].id)
        else {
          setSelected(null)
          setTitleDraft('')
        }
      }
      setDeleteItem(null)
      if (trashOpen) await refreshTrash()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось переместить в корзину')
    } finally {
      setBusy(false)
    }
  }

  const handlePermanentDelete = async () => {
    if (!permanentDeleteItem) return
    const item = permanentDeleteItem
    setBusy(true)
    setError('')
    try {
      await api.deletePageForever(item.id)
      await Promise.all([refreshPages(), refreshTrash()])
      setPermanentDeleteItem(null)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось удалить навсегда')
    } finally {
      setBusy(false)
    }
  }

  const breadcrumbs = useMemo(() => {
    if (!selected) return []
    const byId = new Map(pages.map((item) => [item.id, item]))
    const result: PageSummary[] = []
    const visited = new Set<number>()
    let current = byId.get(selected.id)
    while (current && !visited.has(current.id)) {
      result.unshift(current)
      visited.add(current.id)
      current = current.parent_id === null ? undefined : byId.get(current.parent_id)
    }
    return result
  }, [pages, selected])

  const hasFolderCover = Boolean(selected?.is_folder && selected.cover_type !== 'none')
  const folderActionClass = hasFolderCover ? 'text-white/75 hover:bg-white/15 hover:text-white' : 'text-neutral-500 hover:bg-neutral-100 hover:text-neutral-900'

  if (authLoading) {
    return <div className="flex min-h-screen items-center justify-center bg-canvas"><Loader2 className="animate-spin text-neutral-400" /></div>
  }
  if (!user) return <Login onLogin={handleLogin} />

  return (
    <div className="flex h-screen overflow-hidden bg-canvas text-ink" style={{ height: '100dvh' }}>
      <Sidebar
        pages={pages}
        selectedId={selected?.id}
        username={user.username}
        open={sidebarOpen}
        onClose={() => setSidebarOpen(false)}
        onSelect={(id) => void handleSelect(id)}
        onCreate={(id) => void handleCreate(id)}
        onCreateFolder={(id) => void handleCreateFolder(id)}
        onAction={handleItemAction}
        onOpenTrash={() => void handleTrashOpen()}
        onLogout={() => void handleLogout()}
      />
      <main className="flex min-h-0 min-w-0 flex-1 flex-col bg-white pb-[env(safe-area-inset-bottom)]">
        <header className="flex min-h-16 shrink-0 items-center gap-2 border-b border-line bg-white px-3 py-2 md:h-16 md:gap-4 md:px-5 md:py-0">
          <button type="button" onClick={() => setSidebarOpen(true)} className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg text-neutral-500 hover:bg-neutral-100 md:hidden" aria-label="Открыть меню"><Menu size={20} /></button>
          <div className="hidden min-w-0 flex-1 items-center gap-1 text-sm text-neutral-400 md:flex">
            <span className="shrink-0">Документы</span>
            {breadcrumbs.map((item, index) => (
              <span key={item.id} className="flex min-w-0 items-center gap-1">
                <ChevronRight size={13} className="shrink-0" />
                <button type="button" onClick={() => void handleSelect(item.id)} className={`truncate rounded px-1 py-0.5 hover:bg-neutral-100 hover:text-neutral-800 ${index === breadcrumbs.length - 1 ? 'text-neutral-700' : ''}`}>{item.title}</button>
              </span>
            ))}
          </div>
          <div className="min-w-0 flex-1 md:hidden">
            <div className="truncate text-sm font-medium text-neutral-800">{selected?.title ?? 'Nota'}</div>
            <div className="mt-0.5 text-[11px] text-neutral-400">{selected?.is_folder ? 'Папка' : selected ? 'Страница' : 'База знаний'}</div>
          </div>
          <div className="hidden shrink-0 items-center gap-1 md:flex">
            {selected && <button type="button" onClick={() => setShareItem(selected)} className="mr-2 flex h-9 items-center gap-2 rounded-lg border border-line px-3 text-xs text-neutral-500 hover:bg-neutral-50"><Share2 size={15} /><span className="hidden lg:inline">Доступ</span></button>}
            {selected && !selected.is_folder && <button type="button" onClick={() => setExportOpen(true)} className="mr-2 flex h-9 items-center gap-2 rounded-lg border border-line px-3 text-xs text-neutral-500 hover:bg-neutral-50"><Download size={15} /><span className="hidden lg:inline">Экспорт</span></button>}
            <button type="button" onClick={() => setImportOpen(true)} className="mr-2 flex h-9 items-center gap-2 rounded-lg border border-line px-3 text-xs text-neutral-500 hover:bg-neutral-50"><Upload size={15} /><span className="hidden lg:inline">Импорт</span></button>
            <button type="button" onClick={() => setSearchOpen(true)} className="mr-2 flex h-9 items-center gap-2 rounded-lg border border-line px-3 text-xs text-neutral-500 hover:bg-neutral-50">
              <Search size={15} />
              <span className="hidden lg:inline">Поиск</span>
              <kbd className="hidden rounded border border-line bg-canvas px-1.5 py-0.5 text-[10px] text-neutral-400 lg:inline">Ctrl K</kbd>
            </button>
            {selected && <>
              <button type="button" title={selected.is_folder ? 'Переместить папку' : 'Переместить страницу'} onClick={() => setMoveItem(selected)} className="flex h-9 w-9 items-center justify-center rounded-lg text-neutral-400 hover:bg-neutral-100 hover:text-neutral-800"><Folder size={17} /></button>
              <button type="button" title={selected.is_folder ? 'Удалить папку' : 'Удалить страницу'} onClick={() => setDeleteItem(selected)} className="flex h-9 w-9 items-center justify-center rounded-lg text-neutral-400 hover:bg-red-50 hover:text-red-600"><Trash2 size={17} /></button>
            </>}
          </div>
          <div className="flex shrink-0 items-center gap-1 md:hidden">
            <button type="button" onClick={() => setSearchOpen(true)} className="flex h-11 w-11 items-center justify-center rounded-lg text-neutral-500 hover:bg-neutral-100" aria-label="Поиск"><Search size={19} /></button>
            <MobileHeaderMenu
              page={selected}
              onShare={() => { if (selected) setShareItem(selected) }}
              onExport={() => { if (selected) setExportOpen(true) }}
              onImport={() => setImportOpen(true)}
              onMove={() => { if (selected) setMoveItem(selected) }}
              onDelete={() => { if (selected) setDeleteItem(selected) }}
            />
          </div>
        </header>

        {selected ? (
          <section className="flex min-h-0 flex-1 flex-col">
            <div className={`relative shrink-0 overflow-hidden border-b ${hasFolderCover ? 'min-h-[200px] border-transparent sm:min-h-[240px]' : 'border-line bg-white'}`}>
              {selected.is_folder && <FolderCover page={selected} />}
              <div className={`relative mx-auto max-w-3xl px-4 pb-5 pt-5 sm:px-8 sm:pt-7 ${hasFolderCover ? 'flex min-h-[200px] flex-col justify-end text-white sm:min-h-[240px]' : ''}`}>
                <div className="flex items-center gap-2 sm:gap-3">
                  {selected.is_folder && <FolderIcon page={selected} size={36} className={`shrink-0 ${hasFolderCover ? 'text-white/80' : 'text-neutral-400'}`} />}
                  <input
                  value={titleDraft}
                  onChange={(event) => setTitleDraft(event.target.value)}
                  onBlur={() => void saveTitle()}
                  onKeyDown={(event) => { if (event.key === 'Enter') event.currentTarget.blur() }}
                  placeholder={selected.is_folder ? 'Название папки' : 'Название страницы'}
                  className={`title-input w-full min-w-0 flex-1 bg-transparent text-2xl font-semibold tracking-tight outline-none sm:text-3xl ${hasFolderCover ? 'text-white placeholder:text-white/60' : 'placeholder:text-neutral-300'}`}
                  />
                </div>
                <div className={`mt-3 flex flex-wrap items-center justify-between gap-3 text-xs ${hasFolderCover ? 'text-white/70' : 'text-neutral-400'}`}>
                  <span>{selected.is_folder ? `Папка · элементов: ${pages.filter((item) => item.parent_id === selected.id).length}` : `Обновлено ${formatDate(selected.updated_at)}`}</span>
                  {selected.is_folder ? (
                    <div className="flex flex-wrap gap-1">
                      <button type="button" onClick={() => setIconPickerOpen(true)} className={`flex items-center gap-1 rounded-md px-2 py-1 ${folderActionClass}`}><Smile size={14} /> Иконка</button>
                      <button type="button" onClick={() => setCoverPickerOpen(true)} className={`flex items-center gap-1 rounded-md px-2 py-1 ${folderActionClass}`}><Image size={14} /> Фон</button>
                      <button type="button" onClick={() => void handleCreate(selected.id)} className={`flex items-center gap-1 rounded-md px-2 py-1 ${folderActionClass}`}><Plus size={14} /> Страница</button>
                      <button type="button" onClick={() => void handleCreateFolder(selected.id)} className={`flex items-center gap-1 rounded-md px-2 py-1 ${folderActionClass}`}><FolderPlus size={14} /> Подпапка</button>
                    </div>
                  ) : (
                    <button type="button" onClick={() => void handleCreate(selected.id)} className="flex items-center gap-1 rounded-md px-2 py-1 text-neutral-500 hover:bg-neutral-100 hover:text-neutral-900"><Plus size={14} /> Вложенная страница</button>
                  )}
                </div>
              </div>
            </div>
            {selected.is_folder ? (
              <FolderView
                items={pages.filter((item) => item.parent_id === selected.id)}
                onSelect={(id) => void handleSelect(id)}
                onCreatePage={() => void handleCreate(selected.id)}
                onCreateFolder={() => void handleCreateFolder(selected.id)}
              />
            ) : (
              <DocumentEditor key={selected.id} page={selected} onSave={saveContent} onContentChange={handleContentChange} />
            )}
          </section>
        ) : workspaceLoading ? (
          <div className="flex flex-1 items-center justify-center"><Loader2 className="animate-spin text-neutral-400" /></div>
        ) : (
          <div className="flex flex-1 flex-col items-center justify-center px-6 text-center">
            <div className="mb-5 flex h-14 w-14 items-center justify-center rounded-2xl border border-line bg-canvas text-neutral-400"><FileText size={25} /></div>
            <h2 className="text-lg font-semibold">Здесь появятся ваши документы</h2>
            <p className="mt-2 max-w-sm text-sm leading-6 text-neutral-400">Создайте страницу, добавляйте вложенные документы и находите их через поиск.</p>
            <div className="mt-6 flex flex-col gap-2 sm:flex-row">
              <button type="button" onClick={() => void handleCreate(null)} className="flex items-center gap-2 rounded-lg bg-neutral-900 px-4 py-2.5 text-sm font-medium text-white hover:bg-neutral-700"><Plus size={16} /> Создать страницу</button>
              <button type="button" onClick={() => void handleCreateFolder(null)} className="flex items-center gap-2 rounded-lg border border-line bg-white px-4 py-2.5 text-sm font-medium text-neutral-700 hover:bg-neutral-50"><FolderPlus size={16} /> Создать папку</button>
            </div>
          </div>
        )}
      </main>

      {shareItem && <ShareModal page={shareItem} onClose={() => setShareItem(null)} />}
      {exportOpen && selected && !selected.is_folder && <ExportModal page={selected} onClose={() => setExportOpen(false)} onExport={handleExport} />}
      {importOpen && <ImportModal
        folders={pages.filter((page) => page.is_folder)}
        defaultParentId={selected?.is_folder ? selected.id : selected?.parent_id ?? null}
        onClose={() => setImportOpen(false)}
        onImported={handleImported}
      />}
      {iconPickerOpen && selected?.is_folder && <AssetPickerModal
        mode="icon"
        initialType={selected.icon_type}
        initialValue={selected.icon_value}
        onClose={() => setIconPickerOpen(false)}
        onSave={(selection: AssetSelection) => saveFolderVisuals({ icon_type: selection.type, icon_value: selection.value })}
      />}
      {coverPickerOpen && selected?.is_folder && <AssetPickerModal
        mode="cover"
        initialType={selected.cover_type}
        initialValue={selected.cover_value}
        onClose={() => setCoverPickerOpen(false)}
        onSave={(selection: AssetSelection) => saveFolderVisuals({ cover_type: selection.type, cover_value: selection.value })}
      />}
      {searchOpen && <SearchModal onClose={() => setSearchOpen(false)} onSelect={(id) => { setSearchOpen(false); void handleSelect(id) }} />}
      {renameItem && <RenameModal page={renameItem} onClose={() => setRenameItem(null)} onSaved={handleRenamed} />}
      {moveItem && <MoveModal page={moveItem} pages={pages} onClose={() => setMoveItem(null)} onMoved={handleMoved} />}
      {deleteItem && <ConfirmModal
        title={deleteItem.is_folder ? 'Переместить папку в корзину?' : 'Переместить страницу в корзину?'}
        description={deleteItem.is_folder ? `Папка «${deleteItem.title}» и все её вложенные элементы будут перемещены в корзину. Их можно будет восстановить.` : `Страница «${deleteItem.title}» будет перемещена в корзину. Её можно будет восстановить.`}
        confirmLabel="В корзину"
        busy={busy}
        onConfirm={() => void handleDeleteConfirm()}
        onClose={() => setDeleteItem(null)}
      />}
      {trashOpen && <TrashModal
        items={trashed}
        loading={trashLoading}
        busy={busy}
        onClose={() => setTrashOpen(false)}
        onRestore={(id) => void handleRestore(id)}
        onDelete={setPermanentDeleteItem}
      />}
      {permanentDeleteItem && <ConfirmModal
        title="Удалить навсегда?"
        description={`«${permanentDeleteItem.title}» и всё его содержимое будут удалены без возможности восстановления.`}
        confirmLabel="Удалить навсегда"
        busy={busy}
        onConfirm={() => void handlePermanentDelete()}
        onClose={() => setPermanentDeleteItem(null)}
      />}
      {error && (
        <div className="fixed bottom-5 left-1/2 z-[90] flex w-[calc(100%_-_1.5rem)] max-w-lg -translate-x-1/2 items-center gap-3 rounded-lg bg-neutral-900 px-4 py-3 text-sm text-white shadow-lg">
          <span>{error}</span>
          <button type="button" onClick={() => setError('')} aria-label="Закрыть"><X size={15} /></button>
        </div>
      )}
    </div>
  )
}
