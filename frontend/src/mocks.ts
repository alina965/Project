import type { Recipe } from './api'
// These screens intentionally have no API integration. State lives only in React.
export const shoppingSeed = [
  { id: 1, name: 'Авокадо', quantity: '2 шт.', checked: false },
  { id: 2, name: 'Хлеб цельнозерновой', quantity: '1 упаковка', checked: false },
  { id: 3, name: 'Помидоры', quantity: '500 г', checked: false },
  { id: 4, name: 'Молоко', quantity: '1 л', checked: true },
]
export const favoriteSeed: Recipe[] = [
  { id: 'mock-toast', name: 'Тост с авокадо', description: 'Хлеб, спелый авокадо и помидоры.', minutes: 10, ingredients: ['Хлеб', 'Авокадо', 'Помидоры'], steps: ['Подсушите хлеб в тостере.', 'Разомните мякоть авокадо вилкой.', 'Выложите на хлеб авокадо и нарезанные помидоры.'] },
  { id: 'mock-bowl', name: 'Овощной боул', description: 'Рис со свежими овощами.', minutes: 25, ingredients: ['Рис', 'Огурцы', 'Помидоры', 'Морковь'], steps: ['Отварите рис по инструкции на упаковке.', 'Вымойте и нарежьте овощи.', 'Соберите всё в глубокой тарелке.'] },
]
