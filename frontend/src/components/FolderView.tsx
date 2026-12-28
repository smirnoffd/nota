import { ChevronRight, Folder, FolderPlus, Plus } from 'lucide-react'
import type { PageSummary } from '../types'
import FolderIcon from './FolderIcon'

type FolderViewProps = {
  items: PageSummary[]
  onSelect: (id: number) => void
  onCreatePage: () => void
  onCreateFolder: () => void
  readOnly?: boolean
}

export default function FolderView({ items, onSelect, onCreatePage, onCreateFolder, readOnly = false }: FolderViewProps) {
  return (
    <div className="min-h-0 flex-1 overflow-y-auto bg-white">
      <div className="mx-auto max-w-3xl px-4 py-5 sm:px-8 sm:py-8">
        <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-sm font-semibold text-neutral-800">Содержимое папки</h2>
            <p className="mt-1 text-xs text-neutral-400">{items.length} {items.length === 1 ? 'элемент' : 'элементов'}</p>
          </div>
          {!readOnly && <div className="flex gap-2">
            <button type="button" onClick={onCreatePage} className="flex min-h-11 items-center gap-1.5 rounded-lg border border-line px-3 py-2 text-xs font-medium text-neutral-600 hover:bg-neutral-50"><Plus size={14} /> Страница</button>
            <button type="button" onClick={onCreateFolder} className="flex min-h-11 items-center gap-1.5 rounded-lg border border-line px-3 py-2 text-xs font-medium text-neutral-600 hover:bg-neutral-50"><FolderPlus size={14} /> Подпапка</button>
          </div>}
        </div>
        {items.length === 0 ? (
          <div className="flex flex-col items-center rounded-xl border border-dashed border-line px-6 py-16 text-center">
            <Folder size={28} className="mb-4 text-neutral-300" />
            <h3 className="text-sm font-medium text-neutral-700">Папка пуста</h3>
            <p className="mt-2 text-xs leading-5 text-neutral-400">{readOnly ? 'В этой папке пока нет элементов' : 'Добавьте страницу или создайте вложенную папку'}</p>
          </div>
        ) : (
          <div className="overflow-hidden rounded-xl border border-line">
            {items.map((item) => (
              <button type="button" key={item.id} onClick={() => onSelect(item.id)} className="flex w-full items-center gap-3 border-b border-line px-3 py-3 text-left last:border-b-0 hover:bg-neutral-50 sm:px-4 sm:py-3.5">
                <FolderIcon page={item} size={18} className="shrink-0 text-neutral-400" />
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium text-neutral-700">{item.title}</span>
                  <span className="mt-0.5 block text-[11px] text-neutral-400">{item.is_folder ? 'Папка' : 'Страница'}</span>
                </span>
                <ChevronRight size={16} className="shrink-0 text-neutral-300" />
              </button>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
