import { useState } from 'react'
import { ChevronDown, ChevronRight, FolderPlus, Plus, Trash2, X } from 'lucide-react'
import type { PageSummary } from '../types'
import FolderIcon from './FolderIcon'
import ItemMenu from './ItemMenu'
import type { ItemAction } from './ItemMenu'
import Logo from './Logo'

type SidebarProps = {
  pages: PageSummary[]
  selectedId?: number
  username: string
  open: boolean
  onClose: () => void
  onSelect: (id: number) => void
  onCreate: (parentId: number | null) => void
  onCreateFolder: (parentId: number | null) => void
  onAction: (action: ItemAction, page: PageSummary) => void
  onOpenTrash: () => void
  onLogout: () => void
}

type TreeNodeProps = {
  page: PageSummary
  pages: PageSummary[]
  selectedId?: number
  depth: number
  collapsed: Set<number>
  onToggle: (id: number) => void
  onSelect: (id: number) => void
  onCreate: (parentId: number) => void
  onCreateFolder: (parentId: number) => void
  onAction: (action: ItemAction, page: PageSummary) => void
}

function TreeNode({ page, pages, selectedId, depth, collapsed, onToggle, onSelect, onCreate, onCreateFolder, onAction }: TreeNodeProps) {
  const children = pages.filter((item) => item.parent_id === page.id)
  const isCollapsed = collapsed.has(page.id)
  return (
    <div>
      <div
        className={`group flex min-h-11 items-center rounded-md pr-1 text-sm transition-colors md:min-h-0 ${selectedId === page.id ? 'bg-neutral-200/70 text-neutral-900' : 'text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900'}`}
        style={{ paddingLeft: `${8 + depth * 14}px` }}
      >
        <button
          type="button"
          className="flex h-9 w-6 shrink-0 items-center justify-center text-neutral-400 md:h-8 md:w-5"
          onClick={() => onToggle(page.id)}
          aria-label={isCollapsed ? 'Развернуть' : 'Свернуть'}
        >
          {children.length > 0 ? isCollapsed ? <ChevronRight size={13} /> : <ChevronDown size={13} /> : <span className="h-1 w-1 rounded-full bg-neutral-300" />}
        </button>
        <button type="button" onClick={() => onSelect(page.id)} className="flex min-h-11 min-w-0 flex-1 items-center gap-2 py-2 text-left md:min-h-0 md:py-1.5">
          <FolderIcon page={page} size={15} className="shrink-0 text-neutral-400" />
          <span className="truncate">{page.title}</span>
        </button>
        <div className="flex shrink-0 items-center opacity-100 md:opacity-0 md:group-hover:opacity-100 md:focus-within:opacity-100">
          <ItemMenu page={page} onAction={onAction} />
          <button
            type="button"
            title="Создать вложенную страницу"
            aria-label="Создать вложенную страницу"
            onClick={() => onCreate(page.id)}
            className="flex h-11 w-11 items-center justify-center rounded text-neutral-400 hover:bg-white hover:text-neutral-800 md:h-6 md:w-6"
          >
            <Plus size={14} />
          </button>
          {page.is_folder && <button
            type="button"
            title="Создать подпапку"
            aria-label="Создать подпапку"
            onClick={() => onCreateFolder(page.id)}
            className="flex h-11 w-11 items-center justify-center rounded text-neutral-400 hover:bg-white hover:text-neutral-800 md:h-6 md:w-6"
          >
            <FolderPlus size={14} />
          </button>}
        </div>
      </div>
      {!isCollapsed && children.map((child) => (
        <TreeNode
          key={child.id}
          page={child}
          pages={pages}
          selectedId={selectedId}
          depth={depth + 1}
          collapsed={collapsed}
          onToggle={onToggle}
          onSelect={onSelect}
          onCreate={onCreate}
          onCreateFolder={onCreateFolder}
          onAction={onAction}
        />
      ))}
    </div>
  )
}

export default function Sidebar({ pages, selectedId, username, open, onClose, onSelect, onCreate, onCreateFolder, onAction, onOpenTrash, onLogout }: SidebarProps) {
  const [collapsed, setCollapsed] = useState<Set<number>>(new Set())
  const roots = pages.filter((page) => page.parent_id === null)
  const toggle = (id: number) => {
    setCollapsed((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  return (
    <>
      {open && <button type="button" aria-label="Закрыть меню" onClick={onClose} className="fixed inset-0 z-30 bg-neutral-900/30 backdrop-blur-sm md:hidden" />}
      <aside className={`fixed inset-y-0 left-0 z-40 flex w-72 max-w-[85vw] shrink-0 flex-col border-r border-line bg-canvas transition-transform duration-200 md:static md:z-auto md:w-72 md:max-w-none md:translate-x-0 ${open ? 'translate-x-0' : '-translate-x-full'}`}>
        <div className="flex min-h-16 items-center gap-2 border-b border-line px-4 py-3 md:h-16 md:px-5 md:py-0">
          <Logo size={32} />
          <div className="min-w-0 flex-1">
            <div className="text-sm font-semibold tracking-tight">Nota</div>
            <div className="text-[11px] text-neutral-400">База знаний</div>
          </div>
          <button type="button" onClick={onClose} className="flex h-11 w-11 items-center justify-center rounded-lg text-neutral-400 hover:bg-neutral-200 md:hidden" aria-label="Закрыть меню"><X size={19} /></button>
        </div>
        <div className="grid grid-cols-2 gap-2 p-3">
          <button type="button" onClick={() => onCreate(null)} className="flex min-h-11 items-center justify-center gap-2 rounded-lg border border-line bg-white px-2 py-2 text-xs font-medium text-neutral-700 shadow-sm transition-colors hover:bg-neutral-50">
            <Plus size={15} />
            Страница
          </button>
          <button type="button" onClick={() => onCreateFolder(null)} className="flex min-h-11 items-center justify-center gap-2 rounded-lg border border-line bg-white px-2 py-2 text-xs font-medium text-neutral-700 shadow-sm transition-colors hover:bg-neutral-50">
            <FolderPlus size={15} />
            Папка
          </button>
        </div>
        <nav className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-2 pb-4" aria-label="Страницы и папки">
          {roots.length === 0 ? (
            <div className="px-4 py-8 text-center text-xs leading-5 text-neutral-400">Создайте первую страницу<br />или папку для базы знаний</div>
          ) : roots.map((page) => (
            <TreeNode
              key={page.id}
              page={page}
              pages={pages}
              selectedId={selectedId}
              depth={0}
              collapsed={collapsed}
              onToggle={toggle}
              onSelect={onSelect}
              onCreate={onCreate}
              onCreateFolder={onCreateFolder}
              onAction={onAction}
            />
          ))}
        </nav>
        <div className="px-3 pb-2">
          <button type="button" onClick={onOpenTrash} className="flex min-h-11 w-full items-center gap-2 rounded-lg px-3 py-2 text-xs text-neutral-500 transition-colors hover:bg-neutral-200/60 hover:text-neutral-900">
            <Trash2 size={15} />
            Корзина
          </button>
        </div>
        <div className="flex items-center justify-between border-t border-line px-5 pt-4" style={{ paddingBottom: 'max(1rem, env(safe-area-inset-bottom))' }}>
          <div className="flex min-w-0 items-center gap-2">
            <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-neutral-200 text-xs font-semibold uppercase">{username.slice(0, 1)}</div>
            <span className="truncate text-xs text-neutral-500">{username}</span>
          </div>
          <button type="button" onClick={onLogout} className="min-h-11 px-2 text-xs text-neutral-400 hover:text-neutral-800">Выйти</button>
        </div>
      </aside>
    </>
  )
}
