import { useEffect, useRef, useState } from 'react'
import { Loader2, Search, X } from 'lucide-react'
import { api } from '../api'
import type { SearchResult } from '../types'
import FolderIcon from './FolderIcon'

type SearchModalProps = {
  onClose: () => void
  onSelect: (id: number) => void
}

export default function SearchModal({ onClose, onSelect }: SearchModalProps) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchResult[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    inputRef.current?.focus()
  }, [])

  useEffect(() => {
    if (!query.trim()) {
      setResults([])
      setLoading(false)
      setError('')
      return
    }
    let cancelled = false
    setLoading(true)
    setError('')
    const timer = setTimeout(() => {
      api.search(query)
        .then((items) => {
          if (!cancelled) setResults(items)
        })
        .catch((reason: Error) => {
          if (!cancelled) setError(reason.message)
        })
        .finally(() => {
          if (!cancelled) setLoading(false)
        })
    }, 250)
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [query])

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center bg-neutral-900/20 px-4 pt-4 backdrop-blur-sm sm:pt-24" onMouseDown={onClose}>
      <div className="w-full max-w-xl overflow-hidden rounded-xl border border-line bg-white shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-center gap-3 border-b border-line px-4">
          <Search size={19} className="text-neutral-400" />
          <input
            ref={inputRef}
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Escape') onClose()
              if (event.key === 'Enter' && results[0]) {
                event.preventDefault()
                onSelect(results[0].id)
              }
            }}
            placeholder="Поиск по страницам…"
            className="h-14 min-w-0 flex-1 bg-transparent text-sm outline-none placeholder:text-neutral-400"
          />
          {loading ? <Loader2 size={17} className="animate-spin text-neutral-400" /> : <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100 hover:text-neutral-700" aria-label="Закрыть"><X size={18} /></button>}
        </div>
        <div className="max-h-96 overflow-y-auto p-2">
          {!query.trim() ? (
            <div className="px-4 py-10 text-center text-sm text-neutral-400">Введите название или текст страницы</div>
          ) : error ? (
            <div className="px-4 py-8 text-center text-sm text-red-500">{error}</div>
          ) : results.length === 0 && !loading ? (
            <div className="px-4 py-10 text-center text-sm text-neutral-400">Ничего не найдено</div>
          ) : results.map((result) => (
            <button type="button" key={result.id} onClick={() => onSelect(result.id)} className="flex w-full items-start gap-3 rounded-lg px-3 py-3 text-left hover:bg-neutral-100">
              <FolderIcon page={result} size={17} className="mt-0.5 shrink-0 text-neutral-400" />
              <span className="min-w-0">
                <span className="block truncate text-sm font-medium text-neutral-800">{result.title}</span>
                {result.snippet && <span className="mt-1 block truncate text-xs text-neutral-400">{result.snippet}</span>}
              </span>
            </button>
          ))}
        </div>
        <div className="border-t border-line bg-canvas px-4 py-2 text-[11px] text-neutral-400">ESC — закрыть · Enter — выбрать результат</div>
      </div>
    </div>
  )
}
