export type AssetSelection = {
  type: string
  value: string
}

export const emojiCategories = [
  { name: 'Смайлы', items: ['😀', '😃', '😄', '😁', '😆', '😅', '😂', '🙂', '😉', '😊', '😍', '🤩', '😘', '😎', '🤔', '🤗', '🤯', '🥳', '😇', '🤠'] },
  { name: 'Природа', items: ['🌿', '🌱', '🌳', '🌲', '🌵', '🌸', '🌼', '🌺', '🍀', '🍁', '🍂', '🍃', '🌊', '🔥', '⭐', '🌙', '☀️', '🌈', '❄️'] },
  { name: 'Животные', items: ['🐶', '🐱', '🐭', '🐹', '🐰', '🦊', '🐻', '🐼', '🐨', '🐯', '🦁', '🐮', '🐷', '🐸', '🐵', '🐔', '🐧', '🐦', '🦆', '🦅'] },
  { name: 'Еда', items: ['🍎', '🍐', '🍊', '🍋', '🍌', '🍉', '🍇', '🍓', '🍒', '🍑', '🥭', '🍍', '🥝', '🍅', '🥑', '🥦', '🌽', '🥕', '🍞', '🧀', '🍕', '🍔', '🍟', '🌮', '🍣', '🍰', '☕'] },
  { name: 'Технологии', items: ['💻', '📱', '⌨️', '🖥️', '💾', '📷', '🎧', '🔌', '💡', '🔦', '🚀', '🛠️', '⚙️', '🔒', '🔑', '📡'] },
  { name: 'Путешествия', items: ['✈️', '🚗', '🚕', '🚙', '🚌', '🚎', '🏎️', '🚓', '🚑', '🚒', '🚐', '🛻', '🚲', '🛵', '🏍️', '🚂', '🚃', '🚅', '🚈', '🚉'] },
  { name: 'Работа', items: ['📁', '📂', '📅', '📆', '📊', '📈', '📉', '📋', '📌', '📎', '✏️', '📝', '💼', '🏢', '🏠'] },
]

export const generatedIconCategories = [
  { name: 'Геометрия', items: [
    { id: 'geo-circle', label: 'Круг' }, { id: 'geo-square', label: 'Квадрат' },
    { id: 'geo-triangle', label: 'Треугольник' }, { id: 'geo-diamond', label: 'Ромб' },
    { id: 'geo-hexagon', label: 'Шестиугольник' }, { id: 'geo-arrow', label: 'Стрелка' },
  ] },
  { name: 'Природа', items: [
    { id: 'nature-leaf', label: 'Лист' }, { id: 'nature-mountain', label: 'Горы' },
    { id: 'nature-sun', label: 'Солнце' }, { id: 'nature-wave', label: 'Волна' },
  ] },
  { name: 'Технологии', items: [
    { id: 'tech-code', label: 'Код' }, { id: 'tech-cloud', label: 'Облако' },
    { id: 'tech-shield', label: 'Защита' }, { id: 'tech-bolt', label: 'Молния' },
  ] },
  { name: 'Абстракция', items: [
    { id: 'abstract-rings', label: 'Кольца' }, { id: 'abstract-grid', label: 'Сетка' },
  ] },
]

export const galleryCovers = [
  { id: 'gallery-1', name: 'Рассвет', gradient: 'linear-gradient(135deg, #f6d365 0%, #fda085 100%)' },
  { id: 'gallery-2', name: 'Небо', gradient: 'linear-gradient(135deg, #a1c4fd 0%, #c2e9fb 100%)' },
  { id: 'gallery-3', name: 'Лес', gradient: 'linear-gradient(135deg, #84fab0 0%, #8fd3f4 100%)' },
  { id: 'gallery-4', name: 'Закат', gradient: 'linear-gradient(135deg, #fbc2eb 0%, #a6c1ee 100%)' },
  { id: 'gallery-5', name: 'Нежность', gradient: 'linear-gradient(135deg, #fdcbf1 0%, #e6dee9 100%)' },
  { id: 'gallery-6', name: 'Ночь', gradient: 'linear-gradient(135deg, #30cfd0 0%, #330867 100%)' },
]

export function isHttpUrl(value: string) {
  try {
    const url = new URL(value)
    return (url.protocol === 'https:' || url.protocol === 'http:') && Boolean(url.host)
  } catch {
    return false
  }
}
