// Adds sample packages through the existing MVP API. Never replaces existing data.
const base = process.env.FRIDGE_URL || 'http://127.0.0.1:8080'
async function api(path, options) {
  const response = await fetch(`${base}/api${path}`, options)
  const data = await response.json()
  if (!response.ok) throw new Error(data.error || `HTTP ${response.status}`)
  return data
}
const { products, today } = await api('/products')
function dateAfter(days) {
  const date = new Date(`${today}T12:00:00Z`)
  date.setUTCDate(date.getUTCDate() + days)
  return date.toISOString().slice(0, 10)
}
const samples = [
  ['Молоко', 'Пастеризованное, 2,5%, 1 л', 2],
  ['Яйца', 'С1, 10 штук', 7],
  ['Мука', 'Пшеничная, высший сорт, 1 кг', 90],
  ['Помидоры', 'Томаты на ветке, 500 г', 1],
  ['Огурцы', 'Короткоплодные, 400 г', 4],
  ['Хлеб', 'Цельнозерновой, 350 г', 0],
  ['Авокадо', '2 штуки', 3],
  ['Творог', '5%, 180 г · пример просроченного продукта', -1],
]
let added = 0
for (const [name, description, offset] of samples) {
  if (products.some(p => p.name.toLowerCase() === name.toLowerCase() && p.description === description)) continue
  await api('/products', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name, description, expiresAt: dateAfter(offset) }) })
  added++
}
console.log(`Добавлено тестовых продуктов: ${added}. Существующие записи сохранены.`)
