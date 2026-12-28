import { useState } from 'react'
import { createPortal } from 'react-dom'
import type { Editor } from '@tiptap/core'
import { Plus, Trash2, X } from 'lucide-react'
import { applyConditionalFormatting, cellColorPresets, newCellRule } from '../tableFormatting'
import type { CellRule } from '../tableFormatting'

function validColor(value: string) {
  return value === '' || !/(url\s*\(|expression|javascript:|<|>|;)/i.test(value)
}

function ColorField({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
  return (
    <div>
      <label className="block text-xs font-medium text-neutral-600">{label}
        <input value={value} onChange={(event) => onChange(event.target.value)} placeholder="#ff0000, rgba(...), linear-gradient(...)" className="mt-1 h-9 w-full rounded-md border border-line px-2 text-xs outline-none focus:border-neutral-400" />
      </label>
      <div className="mt-2 flex flex-wrap gap-1.5">
        {cellColorPresets.map((preset) => <button type="button" key={preset.name} title={preset.name} onClick={() => onChange(preset.value)} className={`h-6 w-6 rounded-full border ${value === preset.value ? 'border-neutral-800 ring-2 ring-neutral-200' : 'border-neutral-300'}`} style={{ background: preset.value || '#ffffff' }} />)}
      </div>
    </div>
  )
}

export default function CellFormattingModal({ editor, onClose }: { editor: Editor; onClose: () => void }) {
  const tableAttributes = editor.getAttributes('table')
  const [rules, setRules] = useState<CellRule[]>(tableAttributes.conditionalRules || [])
  const [defaultColor, setDefaultColor] = useState(tableAttributes.defaultCellColor || '')
  const currentCellAttributes = editor.isActive('tableHeader') ? editor.getAttributes('tableHeader') : editor.getAttributes('tableCell')
  const [manualColor, setManualColor] = useState(currentCellAttributes.cellColor || '')
  const [error, setError] = useState('')

  const updateRule = (id: string, changes: Partial<CellRule>) => {
    setRules((current) => current.map((rule) => rule.id === id ? { ...rule, ...changes } : rule))
  }

  const applyManualColor = () => {
    if (!validColor(manualColor)) {
      setError('Недопустимое значение цвета')
      return
    }
    const type = editor.isActive('tableHeader') ? 'tableHeader' : 'tableCell'
    editor.chain().focus().updateAttributes(type, { cellColor: manualColor }).run()
    onClose()
  }

  const saveRules = () => {
    if (!defaultColor || !validColor(defaultColor) || rules.some((rule) => !validColor(rule.color))) {
      setError('Проверьте цвета: используйте hex, rgba, hsl или linear-gradient')
      return
    }
    editor.chain().focus().updateAttributes('table', { conditionalRules: rules, defaultCellColor: defaultColor }).run()
    applyConditionalFormatting(editor)
    onClose()
  }

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-neutral-900/25 px-4 backdrop-blur-sm" onMouseDown={onClose}>
      <div className="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-xl border border-line bg-white shadow-modal" onMouseDown={(event) => event.stopPropagation()}>
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <h2 className="text-lg font-semibold">Формат ячеек таблицы</h2>
          <button type="button" onClick={onClose} className="rounded-md p-1 text-neutral-400 hover:bg-neutral-100" aria-label="Закрыть"><X size={19} /></button>
        </div>
        <div className="space-y-6 p-5">
          <section>
            <h3 className="text-sm font-semibold">Цвет текущей ячейки</h3>
            <p className="mt-1 text-xs text-neutral-400">Ручной цвет применяется к выбранной ячейке и имеет приоритет, если правило не совпало.</p>
            <div className="mt-3"><ColorField label="HEX, RGBA, HSL или градиент" value={manualColor} onChange={setManualColor} /></div>
            <button type="button" onClick={applyManualColor} className="mt-3 rounded-lg bg-neutral-900 px-4 py-2 text-sm font-medium text-white hover:bg-neutral-700">Применить к ячейке</button>
          </section>
          <section className="border-t border-line pt-5">
            <div className="flex items-center justify-between gap-3">
              <div><h3 className="text-sm font-semibold">Условное форматирование</h3><p className="mt-1 text-xs text-neutral-400">Правила проверяются по тексту ячейки; первое совпадение имеет приоритет.</p></div>
              <button type="button" onClick={() => setRules((current) => [...current, newCellRule()])} className="flex items-center gap-1 rounded-lg border border-line px-3 py-2 text-xs font-medium text-neutral-600 hover:bg-neutral-50"><Plus size={14} /> Правило</button>
            </div>
            <div className="mt-4"><ColorField label="Нейтральный цвет по умолчанию" value={defaultColor} onChange={setDefaultColor} /></div>
            <div className="mt-4 space-y-3">
              {rules.map((rule) => <div key={rule.id} className="rounded-lg border border-line p-3">
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                  <label className="text-xs text-neutral-500">Условие
                    <select value={rule.operator} onChange={(event) => updateRule(rule.id, { operator: event.target.value as CellRule['operator'] })} className="mt-1 h-9 w-full rounded-md border border-line bg-white px-2 text-xs outline-none">
                      <option value="equals">равно</option><option value="notEquals">не равно</option><option value="contains">содержит</option><option value="greater">больше</option><option value="less">меньше</option>
                    </select>
                  </label>
                  <label className="text-xs text-neutral-500">Значение
                    <input value={rule.value} onChange={(event) => updateRule(rule.id, { value: event.target.value })} className="mt-1 h-9 w-full rounded-md border border-line px-2 text-xs outline-none" />
                  </label>
                  <label className="text-xs text-neutral-500">Цвет
                    <input value={rule.color} onChange={(event) => updateRule(rule.id, { color: event.target.value })} className="mt-1 h-9 w-full rounded-md border border-line px-2 text-xs outline-none" />
                  </label>
                </div>
                <div className="mt-2 flex items-center justify-between gap-2">
                  <select value={cellColorPresets.find((preset) => preset.value === rule.color) ? rule.color : 'custom'} onChange={(event) => { if (event.target.value !== 'custom') updateRule(rule.id, { color: event.target.value }) }} className="h-8 rounded-md border border-line bg-white px-2 text-xs text-neutral-500">
                    <option value="custom">Свой цвет</option>
                    {cellColorPresets.filter((preset) => preset.value).map((preset) => <option key={preset.name} value={preset.value}>{preset.name}</option>)}
                  </select>
                  <button type="button" onClick={() => setRules((current) => current.filter((item) => item.id !== rule.id))} className="flex items-center gap-1 text-xs text-neutral-400 hover:text-red-600"><Trash2 size={14} /> Удалить</button>
                </div>
              </div>)}
              {rules.length === 0 && <p className="rounded-lg bg-neutral-50 px-3 py-4 text-center text-xs text-neutral-400">Правил пока нет. Нажмите «Правило», чтобы добавить условие.</p>}
            </div>
          </section>
          {error && <div className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600">{error}</div>}
          <div className="flex justify-end gap-2 border-t border-line pt-4">
            <button type="button" onClick={onClose} className="rounded-lg px-4 py-2 text-sm text-neutral-500 hover:bg-neutral-100">Отмена</button>
            <button type="button" onClick={saveRules} className="rounded-lg bg-neutral-900 px-4 py-2 text-sm font-medium text-white hover:bg-neutral-700">Сохранить правила</button>
          </div>
        </div>
      </div>
    </div>,
    document.body,
  )
}
