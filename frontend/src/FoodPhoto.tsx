import { useState } from 'react'
import { Package } from 'lucide-react'

const productPhotos: [RegExp, string][] = [
  [/молок/i, 'milk'],
  [/яйц|яйко|яйцо/i, 'eggs'],
  [/мук/i, 'flour'],
  [/помид|томат/i, 'tomatoes'],
  [/огур(?:ец|цы|чик|цов)/i, 'cucumber'],
  [/хлеб|батон/i, 'bread'],
  [/авокадо/i, 'avocado'],
  [/творог/i, 'cottage-cheese'],
]
const recipePhotos: Record<string, string> = {
  pancakes: 'pancakes', omelette: 'omelette', salad: 'salad', 'mock-toast': 'toast', 'mock-bowl': 'bowl',
}
const packagePhotos: Record<string, string> = {
  '04600605019351': '/photos/danissimo.png',
}

export default function FoodPhoto({ name, gtin, recipeId, className = 'food-photo' }: { name: string; gtin?: string; recipeId?: string; className?: string }) {
  const [failed, setFailed] = useState(false)
  const packagePhoto = gtin ? packagePhotos[gtin] : undefined
  const photo = recipeId ? recipePhotos[recipeId] : productPhotos.find(([pattern]) => pattern.test(name))?.[1]
  const src = packagePhoto || (photo ? `/photos/${photo}.jpg` : undefined)
  if (!src || failed) return <span className={`${className} photo-placeholder`} role="img" aria-label={name}><Package size={23} strokeWidth={1.4}/></span>
  return <img className={`${className}${packagePhoto ? ' package-photo' : ''}`} src={src} alt={name} loading="lazy" decoding="async" onError={() => setFailed(true)}/>
}
