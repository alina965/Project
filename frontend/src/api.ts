export type Product = { id: string; name: string; description: string; expiresAt: string; gtin?: string }
export type Recipe = { id: string; name: string; description: string; minutes: number; ingredients: string[]; steps: string[] }
export type Draft = Omit<Product, 'id'>
export class ApiError extends Error {
  fields: Record<string, string>; gtin?: string
  constructor(data: { error?: string; fields?: Record<string, string>; gtin?: string }) {
    super(data.error || 'Не удалось выполнить запрос'); this.fields = data.fields || {}; this.gtin = data.gtin
  }
}
export async function api<T>(path: string, options?: RequestInit): Promise<T> {
  let response: Response
  try { response = await fetch(`/api${path}`, options) } catch { throw new Error('Нет связи с сервером. Проверьте, что Go-сервер запущен.') }
  if (!response.ok) {
    let data
    try { data = await response.json() } catch { throw new Error('Сервер недоступен. Попробуйте ещё раз.') }
    throw new ApiError(data)
  }
  if (response.status === 204) return undefined as T
  return response.json() as Promise<T>
}
