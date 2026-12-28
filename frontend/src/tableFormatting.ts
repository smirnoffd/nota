import { mergeAttributes } from '@tiptap/core'
import type { Editor } from '@tiptap/core'
import type { Node } from '@tiptap/pm/model'
import type { DOMOutputSpec } from 'prosemirror-model'
import Table from '@tiptap/extension-table'
import TableRow from '@tiptap/extension-table-row'
import TableHeader from '@tiptap/extension-table-header'
import TableCell from '@tiptap/extension-table-cell'
import { validColor } from './color'

export type CellRule = {
  id: string
  operator: 'equals' | 'notEquals' | 'contains' | 'greater' | 'less'
  value: string
  color: string
}

export const cellColorPresets = [
  { name: 'Нейтральный', value: '' },
  { name: 'Красный', value: '#fee2e2' },
  { name: 'Зелёный', value: '#dcfce7' },
  { name: 'Синий', value: '#dbeafe' },
  { name: 'Жёлтый', value: '#fef3c7' },
  { name: 'Фиолетовый', value: '#ede9fe' },
  { name: 'Радуга', value: 'linear-gradient(135deg, #fecaca, #fde68a, #bbf7d0)' },
  { name: 'Океан', value: 'linear-gradient(135deg, #bfdbfe, #a5f3fc)' },
  { name: 'Закат', value: 'linear-gradient(135deg, #fed7aa, #fbcfe8)' },
]

const cellAttributes = {
  cellColor: {
    default: '',
    parseHTML: (element: HTMLElement) => element.getAttribute('data-cell-color') || '',
  },
  conditionalColor: {
    default: '',
    parseHTML: (element: HTMLElement) => element.getAttribute('data-conditional-color') || '',
  },
  defaultColor: {
    default: '',
    parseHTML: (element: HTMLElement) => element.getAttribute('data-default-color') || '',
  },
}

function safeColor(value: unknown) {
  return typeof value === 'string' && validColor(value) ? value : ''
}

function cellRender(tag: 'td' | 'th') {
  return ({ node, HTMLAttributes }: { node: Node; HTMLAttributes: Record<string, any> }): DOMOutputSpec => {
    const color = safeColor(node.attrs.conditionalColor) || safeColor(node.attrs.cellColor) || safeColor(node.attrs.defaultColor)
    return [tag, mergeAttributes(HTMLAttributes, color ? { style: `background: ${color}` } : {}), 0] as DOMOutputSpec
  }
}

export const tableFormattingExtensions = [
  Table.extend({
    addAttributes() {
      return {
        ...this.parent?.(),
        conditionalRules: {
          default: [],
          parseHTML: (element: HTMLElement) => {
            try {
              return JSON.parse(element.getAttribute('data-conditional-rules') || '[]')
            } catch {
              return []
            }
          },
          renderHTML: (attributes: { conditionalRules?: CellRule[] }) => attributes.conditionalRules?.length ? { 'data-conditional-rules': JSON.stringify(attributes.conditionalRules) } : {},
        },
        defaultCellColor: {
          default: '',
          parseHTML: (element: HTMLElement) => element.getAttribute('data-default-cell-color') || '',
          renderHTML: (attributes: { defaultCellColor?: string }) => attributes.defaultCellColor ? { 'data-default-cell-color': attributes.defaultCellColor } : {},
        },
      }
    },
  }).configure({ resizable: true }),
  TableRow,
  TableHeader.extend({
    addAttributes() {
      return { ...this.parent?.(), ...cellAttributes }
    },
    renderHTML: cellRender('th'),
  }),
  TableCell.extend({
    addAttributes() {
      return { ...this.parent?.(), ...cellAttributes }
    },
    renderHTML: cellRender('td'),
  }),
]

function numericValue(value: string) {
  const normalized = value.trim().replace(',', '.')
  if (normalized === '') return null
  const number = Number(normalized)
  return Number.isFinite(number) ? number : null
}

function equalValues(cellValue: string, ruleValue: string) {
  if (cellValue === ruleValue) return true
  const cellNumber = numericValue(cellValue)
  const ruleNumber = numericValue(ruleValue)
  return cellNumber !== null && ruleNumber !== null && cellNumber === ruleNumber
}

export function ruleMatches(cellText: string, rule: CellRule) {
  const cellValue = cellText.trim()
  const ruleValue = String(rule.value).trim()
  switch (rule.operator) {
    case 'equals': return equalValues(cellValue, ruleValue)
    case 'notEquals': return !equalValues(cellValue, ruleValue)
    case 'contains': return cellValue.includes(ruleValue)
    case 'greater': {
      const cellNumber = numericValue(cellValue)
      const ruleNumber = numericValue(ruleValue)
      return cellNumber !== null && ruleNumber !== null ? cellNumber > ruleNumber : cellValue > ruleValue
    }
    case 'less': {
      const cellNumber = numericValue(cellValue)
      const ruleNumber = numericValue(ruleValue)
      return cellNumber !== null && ruleNumber !== null ? cellNumber < ruleNumber : cellValue < ruleValue
    }
  }
}

export function applyConditionalFormatting(editor: Editor) {
  const transaction = editor.state.tr
  let changed = false
  editor.state.doc.descendants((node, pos) => {
    if (node.type.name !== 'table') return
    const rules = (node.attrs.conditionalRules || []) as CellRule[]
    const defaultColor = node.attrs.defaultCellColor || ''
    node.descendants((cell, cellPos) => {
      if (cell.type.name !== 'tableCell' && cell.type.name !== 'tableHeader') return
      const rule = rules.find((item) => ruleMatches(cell.textContent, item))
      const conditionalColor = rule?.color || ''
      if (cell.attrs.conditionalColor !== conditionalColor || cell.attrs.defaultColor !== defaultColor) {
        transaction.setNodeMarkup(pos + 1 + cellPos, undefined, { ...cell.attrs, conditionalColor, defaultColor })
        changed = true
      }
    })
  })
  if (changed) editor.view.dispatch(transaction)
}

export function newCellRule(): CellRule {
  return {
    id: `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`,
    operator: 'equals',
    value: '',
    color: '#fee2e2',
  }
}
