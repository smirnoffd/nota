import { useEffect, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { EditorContent, useEditor } from '@tiptap/react'
import type { Editor } from '@tiptap/core'
import StarterKit from '@tiptap/starter-kit'
import Placeholder from '@tiptap/extension-placeholder'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import TextAlign from '@tiptap/extension-text-align'
import Underline from '@tiptap/extension-underline'
import {
  AlignCenter,
  AlignJustify,
  AlignLeft,
  AlignRight,
  Bold,
  Code2,
  Columns3,
  Heading1,
  Heading2,
  Heading3,
  Italic,
  List,
  Palette,
  ListChecks,
  ListOrdered,
  Redo2,
  Rows3,
  Strikethrough,
  Table2,
  TextQuote,
  Trash2,
  Underline as UnderlineIcon,
  Undo2,
} from 'lucide-react'
import type { Page, TiptapJSON } from '../types'
import CellFormattingModal from './CellFormattingModal'
import { applyConditionalFormatting, tableFormattingExtensions } from '../tableFormatting'

type SaveState = 'saved' | 'unsaved' | 'saving' | 'error'

type DocumentEditorProps = {
  page: Page
  onSave: (id: number, content: TiptapJSON) => Promise<void>
  onContentChange?: (id: number, content: TiptapJSON) => void
  readOnly?: boolean
}

type ToolButtonProps = {
  label: string
  active?: boolean
  disabled?: boolean
  onClick: () => void
  children: ReactNode
}

function ToolButton({ label, active = false, disabled = false, onClick, children }: ToolButtonProps) {
  return (
    <button
      type="button"
      title={label}
      aria-label={label}
      aria-pressed={active}
      disabled={disabled}
      onClick={onClick}
      className={`flex h-11 w-11 items-center justify-center rounded-md transition-colors disabled:cursor-not-allowed disabled:opacity-40 sm:h-8 sm:w-8 ${active ? 'bg-neutral-200 text-neutral-900' : 'text-neutral-500 hover:bg-neutral-100 hover:text-neutral-900'}`}
    >
      {children}
    </button>
  )
}

function Toolbar({ editor, saveState }: { editor: Editor; saveState: SaveState }) {
  const [tableMenuOpen, setTableMenuOpen] = useState(false)
  const [cellFormatOpen, setCellFormatOpen] = useState(false)
  const [rows, setRows] = useState(3)
  const [columns, setColumns] = useState(3)
  const status = saveState === 'saving' ? 'Сохраняем…' : saveState === 'unsaved' ? 'Не сохранено' : saveState === 'error' ? 'Ошибка сохранения' : 'Сохранено'
  const insertTable = () => {
    editor.chain().focus().insertTable({ rows, cols: columns, withHeaderRow: true }).run()
    setTableMenuOpen(false)
  }
  return (
    <div className="sticky top-0 z-10 border-b border-line bg-white/95 backdrop-blur">
      <div className="mx-auto flex max-w-3xl items-center gap-1 overflow-x-auto px-3 py-2 sm:px-8 sm:py-3">
        <ToolButton label="Заголовок 1" active={editor.isActive('heading', { level: 1 })} onClick={() => editor.chain().focus().toggleHeading({ level: 1 }).run()}>
          <Heading1 size={17} />
        </ToolButton>
        <ToolButton label="Заголовок 2" active={editor.isActive('heading', { level: 2 })} onClick={() => editor.chain().focus().toggleHeading({ level: 2 }).run()}>
          <Heading2 size={17} />
        </ToolButton>
        <ToolButton label="Заголовок 3" active={editor.isActive('heading', { level: 3 })} onClick={() => editor.chain().focus().toggleHeading({ level: 3 }).run()}>
          <Heading3 size={17} />
        </ToolButton>
        <span className="mx-2 h-5 w-px bg-line" />
        <ToolButton label="Полужирный" active={editor.isActive('bold')} onClick={() => editor.chain().focus().toggleBold().run()}>
          <Bold size={17} />
        </ToolButton>
        <ToolButton label="Курсив" active={editor.isActive('italic')} onClick={() => editor.chain().focus().toggleItalic().run()}>
          <Italic size={17} />
        </ToolButton>
        <ToolButton label="Подчёркнутый" active={editor.isActive('underline')} onClick={() => editor.chain().focus().toggleUnderline().run()}>
          <UnderlineIcon size={17} />
        </ToolButton>
        <ToolButton label="Зачёркнутый" active={editor.isActive('strike')} onClick={() => editor.chain().focus().toggleStrike().run()}>
          <Strikethrough size={17} />
        </ToolButton>
        <span className="mx-2 h-5 w-px bg-line" />
        <ToolButton label="Маркированный список" active={editor.isActive('bulletList')} onClick={() => editor.chain().focus().toggleBulletList().run()}>
          <List size={17} />
        </ToolButton>
        <ToolButton label="Нумерованный список" active={editor.isActive('orderedList')} onClick={() => editor.chain().focus().toggleOrderedList().run()}>
          <ListOrdered size={17} />
        </ToolButton>
        <ToolButton label="Чекбоксы" active={editor.isActive('taskList')} onClick={() => editor.chain().focus().toggleTaskList().run()}>
          <ListChecks size={17} />
        </ToolButton>
        <span className="mx-2 h-5 w-px bg-line" />
        <ToolButton label="Код" active={editor.isActive('codeBlock')} onClick={() => editor.chain().focus().toggleCodeBlock().run()}>
          <Code2 size={17} />
        </ToolButton>
        <ToolButton label="Цитата" active={editor.isActive('blockquote')} onClick={() => editor.chain().focus().toggleBlockquote().run()}>
          <TextQuote size={17} />
        </ToolButton>
        <span className="mx-2 h-5 w-px bg-line" />
        <ToolButton label="По левому краю" active={editor.isActive({ textAlign: 'left' })} onClick={() => editor.chain().focus().setTextAlign('left').run()}>
          <AlignLeft size={17} />
        </ToolButton>
        <ToolButton label="По центру" active={editor.isActive({ textAlign: 'center' })} onClick={() => editor.chain().focus().setTextAlign('center').run()}>
          <AlignCenter size={17} />
        </ToolButton>
        <ToolButton label="По правому краю" active={editor.isActive({ textAlign: 'right' })} onClick={() => editor.chain().focus().setTextAlign('right').run()}>
          <AlignRight size={17} />
        </ToolButton>
        <ToolButton label="По ширине" active={editor.isActive({ textAlign: 'justify' })} onClick={() => editor.chain().focus().setTextAlign('justify').run()}>
          <AlignJustify size={17} />
        </ToolButton>
        <span className="mx-2 h-5 w-px bg-line" />
        <ToolButton label="Вставить таблицу" active={editor.isActive('table')} onClick={() => setTableMenuOpen((open) => !open)}>
          <Table2 size={17} />
        </ToolButton>
        {editor.isActive('table') && <ToolButton label="Цвет ячеек" onClick={() => setCellFormatOpen(true)}>
          <Palette size={17} />
        </ToolButton>}
        {editor.isActive('table') && <>
          <ToolButton label="Добавить строку" onClick={() => editor.chain().focus().addRowAfter().run()}>
            <Rows3 size={17} />
          </ToolButton>
          <ToolButton label="Добавить столбец" onClick={() => editor.chain().focus().addColumnAfter().run()}>
            <Columns3 size={17} />
          </ToolButton>
          <ToolButton label="Удалить таблицу" onClick={() => editor.chain().focus().deleteTable().run()}>
            <Trash2 size={17} />
          </ToolButton>
        </>}
        <span className="mx-2 h-5 w-px bg-line" />
        <ToolButton label="Отменить" disabled={!editor.can().undo()} onClick={() => editor.chain().focus().undo().run()}>
          <Undo2 size={17} />
        </ToolButton>
        <ToolButton label="Повторить" disabled={!editor.can().redo()} onClick={() => editor.chain().focus().redo().run()}>
          <Redo2 size={17} />
        </ToolButton>
        <span className={`ml-auto hidden whitespace-nowrap pl-4 text-xs sm:inline ${saveState === 'error' ? 'text-red-600' : 'text-neutral-400'}`}>{status}</span>
      </div>
      {tableMenuOpen && <div className="absolute left-3 right-3 top-14 z-30 rounded-xl border border-line bg-white p-4 shadow-modal sm:left-auto sm:right-4 sm:w-64">
        <div className="mb-3 text-sm font-semibold text-neutral-800">Размер таблицы</div>
        <div className="grid grid-cols-2 gap-3">
          <label className="text-xs font-medium text-neutral-600">Строк
            <input type="number" min="1" max="20" value={rows} onChange={(event) => setRows(Math.min(20, Math.max(1, Number(event.target.value) || 1)))} className="mt-1 h-9 w-full rounded-md border border-line bg-white px-2 text-sm outline-none focus:border-neutral-400" />
          </label>
          <label className="text-xs font-medium text-neutral-600">Столбцов
            <input type="number" min="1" max="20" value={columns} onChange={(event) => setColumns(Math.min(20, Math.max(1, Number(event.target.value) || 1)))} className="mt-1 h-9 w-full rounded-md border border-line bg-white px-2 text-sm outline-none focus:border-neutral-400" />
          </label>
        </div>
        <div className="mt-3 flex gap-2">
          {[2, 3, 4].map((size) => <button type="button" key={size} onClick={() => { setRows(size); setColumns(size) }} className={`flex-1 rounded-md border px-2 py-1.5 text-xs ${rows === size && columns === size ? 'border-neutral-400 bg-neutral-100 text-neutral-900' : 'border-line text-neutral-500 hover:bg-neutral-50'}`}>{size} × {size}</button>)}
        </div>
        <button type="button" onClick={insertTable} className="mt-4 flex h-9 w-full items-center justify-center rounded-lg bg-neutral-900 text-sm font-medium text-white hover:bg-neutral-700">Вставить таблицу</button>
      </div>}
      {cellFormatOpen && <CellFormattingModal editor={editor} onClose={() => setCellFormatOpen(false)} />}
    </div>
  )
}

export default function DocumentEditor({ page, onSave, onContentChange, readOnly = false }: DocumentEditorProps) {
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const editorRef = useRef<Editor | null>(null)
  const dirtyRef = useRef(false)
  const revisionRef = useRef(0)
  const formattingRef = useRef(false)
  const saveRef = useRef(onSave)
  const [saveState, setSaveState] = useState<SaveState>('saved')

  useEffect(() => {
    saveRef.current = onSave
  }, [onSave])

  const applyFormatting = (currentEditor: Editor) => {
    if (formattingRef.current) return
    formattingRef.current = true
    try {
      applyConditionalFormatting(currentEditor)
    } finally {
      formattingRef.current = false
    }
  }

  const editor = useEditor({
    extensions: [
      StarterKit.configure({
        heading: { levels: [1, 2, 3] },
      }),
      Placeholder.configure({ placeholder: 'Начните писать…' }),
      TaskList,
      TaskItem.configure({ nested: true }),
      Underline,
      TextAlign.configure({
        types: ['heading', 'paragraph'],
        alignments: ['left', 'center', 'right', 'justify'],
      }),
      ...tableFormattingExtensions,
    ],
    content: page.content,
    editable: !readOnly,
    editorProps: {
      attributes: {
        class: 'prose-mirror focus:outline-none',
      },
    },
    onCreate: ({ editor: currentEditor }) => applyFormatting(currentEditor),
    onUpdate: ({ editor: currentEditor }) => {
      if (formattingRef.current) return
      applyFormatting(currentEditor)
      onContentChange?.(page.id, currentEditor.getJSON() as TiptapJSON)
      dirtyRef.current = true
      const revision = ++revisionRef.current
      setSaveState('unsaved')
      if (timerRef.current) {
        clearTimeout(timerRef.current)
      }
      timerRef.current = setTimeout(() => {
        timerRef.current = null
        setSaveState('saving')
        saveRef.current(page.id, currentEditor.getJSON() as TiptapJSON)
          .then(() => {
            if (revisionRef.current !== revision) return
            dirtyRef.current = false
            setSaveState('saved')
          })
          .catch(() => {
            if (revisionRef.current === revision) setSaveState('error')
          })
      }, 1000)
    },
  })

  useEffect(() => {
    editorRef.current = editor
  }, [editor])

  useEffect(() => {
    return () => {
      if (timerRef.current) {
        clearTimeout(timerRef.current)
        if (editorRef.current && dirtyRef.current) {
          void saveRef.current(page.id, editorRef.current.getJSON() as TiptapJSON).catch(() => undefined)
        }
      }
    }
  }, [page.id])

  if (!editor) {
    return <div className="flex flex-1 items-center justify-center text-sm text-neutral-400">Загрузка редактора…</div>
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col bg-white">
      {!readOnly && <Toolbar editor={editor} saveState={saveState} />}
      <div className="min-h-0 flex-1 overflow-y-auto">
        <EditorContent editor={editor} className="mx-auto min-h-full w-full max-w-3xl px-4 py-6 sm:px-8 sm:py-10" />
      </div>
    </div>
  )
}
