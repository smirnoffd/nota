import { useEffect, useState } from 'react'
import { Image, Upload, X } from 'lucide-react'
import { api } from '../api'
import { emojiCategories, generatedIconCategories, galleryCovers, isHttpUrl } from '../assetData'
import type { AssetSelection } from '../assetData'
import GeneratedIcon from './GeneratedIcon'

type AssetPickerModalProps = {
  mode: 'icon' | 'cover'
  initialType: string
  initialValue: string
  onClose: () => void
  onSave: (selection: AssetSelection) => Promise<void>
}

export default function AssetPickerModal({ mode, initialType, initialValue, onClose, onSave }: AssetPickerModalProps) {
  const isIcon = mode === 'icon'
  const tabs = isIcon ? ['emoji', 'generated', 'upload', 'url'] : ['gallery', 'upload', 'url']
  const initialTab = tabs.includes(initialType) ? initialType : tabs[0]
  const [tab, setTab] = useState(initialTab)
  const [category, setCategory] = useState(0)
  const [selection, setSelection] = useState<AssetSelection | null>(initialType !== 'none' ? { type: initialType, value: initialValue } : null)
  const [url, setUrl] = useState(initialType === 'url' ? initialValue : '')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    const handleKey = (event: KeyboardEvent) => { if (event.key === 'Escape') onClose() }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [onClose])

  const changeTab = (next: string) => {
    setTab(next)
    setCategory(0)
    setSelection(null)
    setError('')
  }

  const save = async (next: AssetSelection) => {
    setBusy(true)
    setError('')
    try {
      await onSave(next)
      onClose()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось сохранить')
    } finally {
      setBusy(false)
    }
  }

  const apply = () => {
    if (tab === 'url') {
      if (!isHttpUrl(url.trim())) {
        setError('Введите корректную http(s) ссылку')
        return
      }
      void save({ type: 'url', value: url.trim() })
      return
    }
    if (!selection || selection.type !== tab) {
      setError('Сначала выберите элемент')
      return
    }
    void save(selection)
  }

  const upload = async (file?: File) => {
    if (!file) return
    setBusy(true)
    setError('')
    try {
      const asset = await api.uploadAsset(file, mode)
      setSelection({ type: 'upload', value: asset.url })
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось загрузить изображение')
    } finally {
      setBusy(false)
    }
  }

  const categories = tab === 'emoji' ? emojiCategories : generatedIconCategories
  const emojiCategory = emojiCategories[Math.min(category, emojiCategories.length - 1)]
  const generatedCategory = generatedIconCategories[Math.min(category, generatedIconCategories.length - 1)]
  const tabLabel = (value: string) => ({ emoji: 'Эмодзи', generated: 'SVG-иконки', gallery: 'Галерея', upload: 'Загрузить', url: 'По ссылке' })[value]

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={onClose}>
      <div className="max-h-[90dvh] w-full max-w-2xl overflow-y-auto rounded-xl border border-line bg-white shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <div className="flex items-center gap-2">
            <Image size={19} className="text-neutral-400" />
            <h2 className="text-lg font-semibold">{isIcon ? 'Иконка папки' : 'Фон шапки папки'}</h2>
          </div>
          <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={19} /></button>
        </div>
        <div className="p-5">
          <div className="flex flex-wrap gap-2">
            {tabs.map((item) => <button type="button" key={item} onClick={() => changeTab(item)} className={`rounded-lg px-3 py-2 text-xs font-medium ${tab === item ? 'bg-neutral-900 text-white' : 'bg-neutral-100 text-neutral-600 hover:bg-neutral-200'}`}>{tabLabel(item)}</button>)}
          </div>

          {(tab === 'emoji' || tab === 'generated') && <>
            <div className="mt-4 flex gap-1 overflow-x-auto border-b border-line pb-2">
              {categories.map((item, index) => <button type="button" key={item.name} onClick={() => setCategory(index)} className={`whitespace-nowrap rounded-md px-3 py-1.5 text-xs ${category === index ? 'bg-neutral-200 text-neutral-900' : 'text-neutral-500 hover:bg-neutral-100'}`}>{item.name}</button>)}
            </div>
            <div className="mt-4 grid max-h-64 grid-cols-5 gap-2 overflow-y-auto sm:grid-cols-8">
              {tab === 'emoji' ? emojiCategory.items.map((emoji) => <button type="button" key={emoji} onClick={() => setSelection({ type: 'emoji', value: emoji })} className={`flex h-12 items-center justify-center rounded-lg border text-2xl ${selection?.type === 'emoji' && selection.value === emoji ? 'border-neutral-700 bg-neutral-100' : 'border-line hover:bg-neutral-50'}`}>{emoji}</button>) : generatedCategory.items.map((item) => <button type="button" key={item.id} title={item.label} onClick={() => setSelection({ type: 'generated', value: item.id })} className={`flex h-12 items-center justify-center rounded-lg border ${selection?.type === 'generated' && selection.value === item.id ? 'border-neutral-700 bg-neutral-100 text-neutral-900' : 'border-line text-neutral-500 hover:bg-neutral-50'}`}><GeneratedIcon id={item.id} size={28} /></button>)}
            </div>
          </>}

          {tab === 'gallery' && <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
            {galleryCovers.map((cover) => <button type="button" key={cover.id} onClick={() => setSelection({ type: 'gallery', value: cover.id })} className={`rounded-lg border p-2 text-left ${selection?.type === 'gallery' && selection.value === cover.id ? 'border-neutral-700 bg-neutral-100' : 'border-line hover:bg-neutral-50'}`}>
              <div className="h-20 rounded-md" style={{ background: cover.gradient }} />
              <span className="mt-2 block text-xs text-neutral-600">{cover.name}</span>
            </button>)}
          </div>}

          {tab === 'upload' && <div className="mt-5">
            <label className="flex cursor-pointer flex-col items-center rounded-xl border border-dashed border-neutral-300 px-5 py-8 text-center hover:bg-neutral-50">
              <Upload size={25} className="mb-3 text-neutral-400" />
              <span className="text-sm font-medium text-neutral-700">Выберите изображение</span>
              <span className="mt-1 text-xs text-neutral-400">JPEG, PNG, WebP или GIF · до 10 MB</span>
              <input type="file" accept="image/jpeg,image/png,image/webp,image/gif" disabled={busy} onChange={(event) => void upload(event.target.files?.[0])} className="mt-4 text-xs" />
            </label>
            <p className="mt-3 text-xs text-neutral-400">{isIcon ? 'Рекомендуется размер 280×280 px' : 'Совет: ширина должна быть от 1500 px'}</p>
            {selection?.type === 'upload' && <img src={selection.value} alt="Предпросмотр" className={`mt-4 rounded-lg border border-line object-cover ${isIcon ? 'h-28 w-28' : 'h-32 w-full'}`} />}
          </div>}

          {tab === 'url' && <div className="mt-5">
            <label className="block text-xs font-medium text-neutral-600">Ссылка на изображение
              <input value={url} onChange={(event) => setUrl(event.target.value)} placeholder="https://example.com/image.jpg" className="mt-2 h-10 w-full rounded-lg border border-line px-3 text-sm outline-none focus:border-neutral-400" />
            </label>
            <p className="mt-3 text-xs text-neutral-400">{isIcon ? 'Рекомендуется квадратное изображение 280×280 px' : 'Совет: ширина должна быть от 1500 px'}</p>
            {isHttpUrl(url.trim()) && <img src={url.trim()} alt="Предпросмотр" referrerPolicy="no-referrer" className={`mt-4 rounded-lg border border-line object-cover ${isIcon ? 'h-28 w-28' : 'h-32 w-full'}`} />}
          </div>}

          {error && <div className="mt-4 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600">{error}</div>}
          <div className="mt-6 flex items-center justify-between gap-3">
            <button type="button" disabled={busy} onClick={() => void save({ type: 'none', value: '' })} className="text-xs text-neutral-400 hover:text-red-600 disabled:opacity-50">Убрать</button>
            <div className="flex gap-2">
              <button type="button" onClick={onClose} className="rounded-lg px-4 py-2 text-sm text-neutral-500 hover:bg-neutral-100">Отмена</button>
              <button type="button" disabled={busy} onClick={apply} className="rounded-lg bg-neutral-900 px-4 py-2 text-sm font-medium text-white hover:bg-neutral-700 disabled:opacity-50">{busy ? 'Сохраняем…' : 'Применить'}</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
