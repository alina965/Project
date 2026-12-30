// Refreshes the local photo collection and its attribution manifest.
import { writeFile, readFile, mkdir, access } from 'node:fs/promises'
const root = new URL('../', import.meta.url)
const photos = [
  ['groceries', 'Vegetable'], ['milk', 'Milk'], ['eggs', 'Egg as food'],
  ['flour', 'Flour'], ['tomatoes', 'Tomato'], ['cucumber', 'Cucumber'],
  ['bread', 'Bread'], ['avocado', 'Avocado'], ['cottage-cheese', 'Cottage cheese'],
  ['pancakes', 'Crepe'], ['omelette', 'Omelette'], ['salad', 'Salad'],
  ['toast', 'Avocado toast'], ['bowl', 'Buddha bowl'],
]
const headers = { 'User-Agent': 'SmartFridge-MVP/1.0 (local educational photo collection)' }
async function json(url) {
  const response = await fetch(url, { headers, signal: AbortSignal.timeout(30000) })
  if (!response.ok) throw new Error(`HTTP ${response.status}: ${url}`)
  return response.json()
}
const query = new URLSearchParams({ action: 'query', titles: photos.map(p => p[1]).join('|'), prop: 'pageimages', redirects: '1', pithumbsize: '800', pilimit: '30', format: 'json' })
const data = await json(`https://en.wikipedia.org/w/api.php?${query}`)
const pages = Object.values(data.query.pages)
const redirects = data.query.redirects || []
const resolved = photos.map(([file, title]) => {
  title = redirects.find(r => r.from === title)?.to || title
  const page = pages.find(p => p.title === title)
  if (!page?.pageimage) throw new Error(`No photo for ${title}`)
  const selected = { eggs: 'Egg cartons with chicken eggs 01.jpg', flour: 'Wheat flour.jpg', avocado: 'Avocado - single and halved.jpg', salad: 'Tomato and cucumber salad.jpg' }
  return { file, title, commons: selected[file] || page.pageimage }
})
const metadataQuery = new URLSearchParams({ action: 'query', titles: resolved.map(p => `File:${p.commons}`).join('|'), prop: 'imageinfo', iiprop: 'url|extmetadata', iiurlwidth: '960', format: 'json' })
const metadata = await json(`https://commons.wikimedia.org/w/api.php?${metadataQuery}`)
const images = Object.values(metadata.query.pages)
const strip = html => html?.replace(/<[^>]*>/g, '').replace(/\s+/g, ' ').trim() || ''
const manifest = []
const target = new URL('public/photos/', root)
await mkdir(target, { recursive: true })
const previous = await readFile(new URL('photo-sources.json', root), 'utf8').then(JSON.parse).catch(() => [])
for (let i = 0; i < resolved.length; i += 3) {
  const results = await Promise.allSettled(resolved.slice(i, i + 3).map(async photo => {
    const info = images.find(p => p.title.replaceAll('_', ' ') === `File:${photo.commons}`.replaceAll('_', ' '))?.imageinfo?.[0]
    if (!info) throw new Error(`Missing metadata: ${photo.commons}`)
    const existing = previous.find(p => p.file === photo.file && p.commons === photo.commons)
    if (existing && await access(new URL(`${photo.file}.jpg`, target)).then(() => true).catch(() => false)) { manifest.push(existing); return }
    const url = info.thumburl || info.url
    const response = await fetch(url, { headers, signal: AbortSignal.timeout(30000) })
    if (!response.ok || !response.headers.get('content-type')?.startsWith('image/')) throw new Error(`${photo.file}: HTTP ${response.status}`)
    const buffer = Buffer.from(await response.arrayBuffer())
    await writeFile(new URL(`${photo.file}.jpg`, target), buffer)
    const meta = info.extmetadata || {}
    manifest.push({ ...photo, url, source: info.descriptionurl, author: strip(meta.Artist?.value), license: strip(meta.LicenseShortName?.value), licenseUrl: meta.LicenseUrl?.value })
    console.log(`${photo.file}: ${Math.round(buffer.length / 1024)} KB`)
  }))
  const failed = results.filter(r => r.status === 'rejected')
  if (failed.length) throw new AggregateError(failed.map(r => r.reason))
}
await writeFile(new URL('photo-sources.json', root), JSON.stringify(manifest, null, 2) + '\n')
await writeFile(new URL('CREDITS.md', target), '# Photos\n\nPhotographs from Wikimedia Commons. Used as illustrative category images, not photographs of individual stored packages. Images are displayed with CSS cropping; original files retain their own licenses.\n\n' + manifest.map(p => `- **${p.file}.jpg** — ${p.author}. [${p.commons}](${p.source}). [${p.license}](${p.licenseUrl || p.source}).`).join('\n') + '\n')
