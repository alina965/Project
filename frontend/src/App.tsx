import { useCallback, useEffect, useRef, useState } from 'react'
import type { FormEvent, ReactNode } from 'react'
import { Refrigerator, CookingPot, ShoppingBasket, Heart, Bell, Plus, ScanLine, ArrowUpRight, ArrowRight, Search, X, Trash2, Leaf, Clock3, Check, CircleHelp, ChevronRight, LoaderCircle, CalendarDays, SlidersHorizontal, RefreshCw, CheckCheck } from 'lucide-react'
import { api, ApiError } from './api'
import type { Product, Recipe, Draft } from './api'
import { favoriteSeed, shoppingSeed } from './mocks'
import FoodPhoto from './FoodPhoto'

type Page = 'products' | 'recipes' | 'shopping' | 'favorites' | 'notifications'
type Filter = 'all' | 'soon' | 'expired'
const pages = [
  { id: 'products', label: 'Мои продукты', icon: Refrigerator },
  { id: 'recipes', label: 'Рецепты', icon: CookingPot },
  { id: 'shopping', label: 'Список покупок', icon: ShoppingBasket },
  { id: 'favorites', label: 'Избранное', icon: Heart },
  { id: 'notifications', label: 'Напоминания', icon: Bell },
] as const
const blank: Draft = { name: '', description: '', expiresAt: '' }
function localDate() { const d = new Date(); return `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')}` }
function days(date: string, today: string) { return Math.round((Date.parse(date+'T00:00:00Z')-Date.parse(today+'T00:00:00Z'))/86400000) }
function formatDate(date: string) { return date.split('-').reverse().join('.') }
function Modal({ title, children, onClose }: { title: string; children: ReactNode; onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => { const d = ref.current!; d.showModal(); return () => d.close() }, [])
  return <dialog ref={ref} onCancel={e => { e.preventDefault(); onClose() }} onClick={e => { if (e.target === e.currentTarget) onClose() }} aria-labelledby="dialog-title"><div className="modal-head"><h2 id="dialog-title">{title}</h2><button className="icon-button" onClick={onClose} aria-label="Закрыть"><X size={21}/></button></div>{children}</dialog>
}
function RecipeCard({ recipe, onOpen, favorite, onRemove }: { recipe: Recipe; onOpen: () => void; favorite?: boolean; onRemove?: () => void }) {
  return <article className="recipe-card"><button className={`recipe-picture picture-${recipe.id}`} onClick={onOpen} aria-label={`Открыть ${recipe.name}`}><FoodPhoto name={recipe.name} recipeId={recipe.id} className="recipe-photo"/><span className="time-tag"><Clock3 size={14}/>{recipe.minutes} мин</span></button>{favorite && <button className="favorite-button" onClick={onRemove} aria-label={`Убрать ${recipe.name} из избранного`}><Heart size={19} fill="currentColor"/></button>}<div className="recipe-body"><span className="eyebrow">{favorite ? 'ВАША КОЛЛЕКЦИЯ' : 'ВСЕ ПРОДУКТЫ ЕСТЬ'}</span><h3><button className="text-button" onClick={onOpen}>{recipe.name}</button></h3><p>{recipe.description}</p><button className="recipe-link" onClick={onOpen}>Открыть рецепт <ArrowRight size={17}/></button></div></article>
}

export default function App() {
  const [page, setPage] = useState<Page>('products')
  const [products, setProducts] = useState<Product[]>([])
  const [today, setToday] = useState(localDate())
  const [recipes, setRecipes] = useState<Recipe[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [toast, setToast] = useState('')
  const [search, setSearch] = useState('')
  const [filter, setFilter] = useState<Filter>('all')
  const [draft, setDraft] = useState<Draft | null>(null)
  const [fields, setFields] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState('')
  const [saving, setSaving] = useState(false)
  const [scanning, setScanning] = useState(false)
  const [scanError, setScanError] = useState('')
  const [selected, setSelected] = useState<Recipe | null>(null)
  const [deleting, setDeleting] = useState<Product | null>(null)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState('')
  const [shopping, setShopping] = useState(shoppingSeed)
  const [newItem, setNewItem] = useState('')
  const [favorites, setFavorites] = useState(favoriteSeed)
  const [readNotices, setReadNotices] = useState(false)
  const [emailEnabled, setEmailEnabled] = useState(true)
  const [help, setHelp] = useState(false)
  const fileInput = useRef<HTMLInputElement>(null)
  const mock = ['shopping','favorites','notifications'].includes(page)
  const refresh = useCallback(async () => {
    setLoading(true); setLoadError('')
    try { const [p, r] = await Promise.all([api<{ products: Product[]; today: string }>('/products'), api<{ recipes: Recipe[] }>('/recipes')]); setProducts(p.products); setToday(p.today); setRecipes(r.recipes) }
    catch (e) { setLoadError((e as Error).message) } finally { setLoading(false) }
  }, [])
  useEffect(() => { void refresh() }, [refresh])
  useEffect(() => { const id = setTimeout(() => setToast(''), 4500); return () => clearTimeout(id) }, [toast])
  useEffect(() => { const id = setInterval(() => { void refresh() }, 60000); const onFocus = () => { void refresh() }; window.addEventListener('focus', onFocus); return () => { clearInterval(id); window.removeEventListener('focus', onFocus) } }, [refresh])
  const soon = products.filter(p => days(p.expiresAt, today) >= 0 && days(p.expiresAt, today) <= 2)
  const expired = products.filter(p => p.expiresAt < today)
  const shown = products.filter(p => (filter === 'all' || (filter === 'soon' ? soon.includes(p) : expired.includes(p))) && `${p.name} ${p.description}`.toLowerCase().includes(search.trim().toLowerCase()))
  function navigate(id: Page) { setPage(id); setSearch(''); setFilter('all'); if (id === 'products' || id === 'recipes') void refresh() }
  function openDraft(value: Draft = { ...blank }) { setFields({}); setFormError(''); setDraft(value) }
  async function save(e: FormEvent) {
    e.preventDefault(); if (!draft || saving) return
    const next: Record<string,string> = {}; if (!draft.name.trim()) next.name = 'Введите название'; if (!draft.expiresAt) next.expiresAt = 'Укажите дату с упаковки'
    setFields(next); if (Object.keys(next).length) return
    setSaving(true); setFormError('')
    try { await api('/products', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(draft) }); setDraft(null); setToast('Продукт добавлен в холодильник'); await refresh() }
    catch (e) { if (e instanceof ApiError) setFields(e.fields); setFormError((e as Error).message) } finally { setSaving(false) }
  }
  async function scan(file?: File) {
    if (!file) return
    setScanError(''); if (!['image/jpeg','image/png'].includes(file.type)) { setScanError('Выберите фото в JPG или PNG'); return }
    if (file.size > 10 * 1024 * 1024) { setScanError('Фото слишком большое. Максимум 10 МБ'); return }
    setScanning(true)
    const body = new FormData(); body.append('photo', file)
    try { const result = await api<{ name: string; description: string; gtin: string }>('/scan', { method: 'POST', body }); openDraft({ ...result, expiresAt: '' }) }
    catch (e) { setScanError((e as Error).message); if (e instanceof ApiError && e.gtin) { openDraft({ ...blank, gtin: e.gtin }); setFormError(e.message) } }
    finally { setScanning(false); if (fileInput.current) fileInput.current.value = '' }
  }
  async function removeProduct() {
    if (!deleting || deleteBusy) return
    setDeleteBusy(true); setDeleteError('')
    try {
      await api(`/products/${encodeURIComponent(deleting.id)}`, { method: 'DELETE' })
      setDeleting(null); setToast('Продукт удалён из холодильника'); await refresh()
    } catch (e) { setDeleteError((e as Error).message) }
    finally { setDeleteBusy(false) }
  }
  return <div className="app-shell">
    <aside className="sidebar"><a className="brand" href="#" onClick={e => { e.preventDefault(); navigate('products') }}><span className="brand-mark"><Refrigerator size={25}/></span><span>Умный<br/>холодильник<span className="brand-dot">.</span></span></a><div className="workspace-label">Моя кухня</div><nav aria-label="Главное меню">{pages.map(({id, label, icon: Icon}) => <button key={id} aria-label={label} className={`nav-item ${page === id ? 'active' : ''}`} onClick={() => navigate(id)}><Icon size={20}/><span>{label}</span>{id === 'products' && <span className="nav-count">{products.length}</span>}</button>)}</nav><div className="sidebar-bottom"><button className="help-button" onClick={() => setHelp(true)}><CircleHelp size={19}/>Как это работает<ArrowUpRight size={16}/></button><div className="version">Умный холодильник · MVP</div></div></aside>
    <div className="main-shell"><header className="topbar"><div className="breadcrumbs">Моя кухня<ChevronRight size={14}/><span>{pages.find(p => p.id === page)?.label}</span></div></header>
    <main><div className="page-title"><div><h1>{pages.find(p => p.id === page)?.label}</h1><p>{page === 'products' ? 'Продукты, которые есть дома, и их сроки годности.' : page === 'recipes' ? 'Блюда из продуктов в вашем холодильнике.' : page === 'shopping' ? 'Составьте список перед походом в магазин.' : page === 'favorites' ? 'Сохранённые рецепты.' : 'Продукты, у которых скоро заканчивается срок.'}</p></div>{page === 'products' && <button className="button primary" onClick={() => openDraft()}><Plus size={18}/>Добавить продукт</button>}</div>
    {!mock && loadError && <div className="error-banner" role="alert"><span>{loadError}</span><button onClick={() => void refresh()}><RefreshCw size={16}/>Повторить</button></div>}
    {page === 'products' && <>
      <section className="hero"><div className="hero-copy"><span className="hero-label">На сегодня</span><h2>Что приготовить<br/>из ваших запасов?</h2><p>Покажем рецепты, для которых<br className="desktop-break"/> всё уже есть в холодильнике.</p><button className="hero-link" onClick={() => navigate('recipes')}>Посмотреть рецепты<ArrowRight size={18}/></button></div><img className="hero-photo" src="/photos/groceries.jpg" alt="Свежие овощи на кухонном столе" fetchPriority="high"/></section>
      <div className="stats-grid"><button className={`stat-card ${filter === 'all' ? 'selected' : ''}`} onClick={() => setFilter('all')}><span className="stat-icon sage"><Refrigerator size={21}/></span><div><span>Всего продуктов</span><strong>{products.length}<small>в холодильнике</small></strong></div><ArrowUpRight size={17}/></button><button className={`stat-card ${filter === 'soon' ? 'selected' : ''}`} onClick={() => setFilter('soon')}><span className="stat-icon sand"><Clock3 size={21}/></span><div><span>Использовать скорее</span><strong>{soon.length}<small>срок в ближайшие 2 дня</small></strong></div><ArrowUpRight size={17}/></button><button className="stat-card" onClick={() => navigate('recipes')}><span className="stat-icon peach"><CookingPot size={21}/></span><div><span>Можно приготовить</span><strong>{recipes.length}<small>из ваших продуктов</small></strong></div><ArrowUpRight size={17}/></button></div>
      <section className="inventory"><div className="section-heading"><h2>В вашем холодильнике <span className="count-chip">{products.length}</span></h2><span className="sort-label"><SlidersHorizontal size={15}/>По сроку годности</span></div><div className="inventory-toolbar"><div className="tabs" aria-label="Фильтр продуктов">{([['all','Все продукты'],['soon','Скоро истекает'],['expired','Просроченные']] as const).map(([id,label]) => <button key={id} className={filter === id ? 'tab active' : 'tab'} onClick={() => setFilter(id)}>{label}{id === 'expired' && expired.length > 0 && <span>{expired.length}</span>}</button>)}</div><label className="search"><Search size={17}/><input placeholder="Найти продукт" aria-label="Найти продукт" value={search} onChange={e => setSearch(e.target.value)}/></label></div>
      {loading && products.length === 0 ? <div className="empty"><LoaderCircle className="spin"/><h3>Загружаем продукты…</h3></div> : shown.length === 0 ? <div className="empty"><span className="empty-icon"><Refrigerator size={35}/></span><h3>{products.length === 0 ? 'Пока нет продуктов' : 'Ничего не найдено'}</h3><p>{products.length === 0 ? 'Добавьте первую покупку — мы поможем следить за сроками.' : 'Попробуйте другой запрос или выберите все продукты.'}</p>{products.length === 0 ? <div className="empty-actions"><button className="button primary" onClick={() => openDraft()}><Plus size={17}/>Добавить вручную</button><button className="button secondary" disabled={scanning} onClick={() => fileInput.current?.click()}><ScanLine size={17}/>{scanning ? 'Распознаём код' : 'Загрузить фото кода'}</button></div> : <button className="button secondary" onClick={() => { setSearch(''); setFilter('all') }}>Сбросить фильтры</button>}</div> : <div className="product-list"><div className="list-labels"><span>ПРОДУКТ</span><span>ГОДЕН ДО</span></div>{shown.map(p => { const left = days(p.expiresAt, today); return <div className="product-row" key={p.id}><FoodPhoto name={p.name} gtin={p.gtin}/><div className="product-info"><h3>{p.name}</h3>{p.description && <p>{p.description}</p>}</div><div className="expiry"><strong>{formatDate(p.expiresAt)}</strong><span className={left < 0 ? 'expired' : left <= 2 ? 'soon' : 'fresh'}>{left < 0 ? 'Просрочен' : left === 0 ? 'Сегодня' : left === 1 ? 'Завтра' : left === 2 ? 'Через 2 дня' : 'В запасе'}</span></div><button className="icon-button delete-product" aria-label={`Удалить ${p.name}`} title="Удалить продукт" onClick={() => { setDeleteError(''); setDeleting(p) }}><Trash2 size={17}/></button></div> })}</div>}
      </section><section className="scan-strip"><div className="scan-strip-icon"><ScanLine size={29}/></div><div><h3>Добавить по коду на упаковке</h3><p>Загрузите крупное фото кода «Честный знак», а дату годности укажите сами.</p></div><button className="button secondary" disabled={scanning} onClick={() => fileInput.current?.click()}>{scanning ? <LoaderCircle size={17} className="spin"/> : <ScanLine size={17}/>} {scanning ? 'Распознаём код' : 'Загрузить фото кода'}</button></section>
      {scanError && <div className="error-banner" role="alert"><span>{scanError}. Попробуйте другое фото или добавьте продукт вручную.</span><button onClick={() => openDraft()}>Ввести вручную<ArrowRight size={16}/></button></div>}
      <input ref={fileInput} type="file" accept="image/jpeg,image/png" className="visually-hidden" aria-label="Фото кода маркировки" onChange={e => void scan(e.target.files?.[0])}/>
    </>}
    {page === 'recipes' && <><div className="recipe-intro"><span className="stat-icon sage"><CookingPot size={24}/></span><div><h3>Можно приготовить сейчас</h3><p>Здесь только блюда, для которых есть все ингредиенты. Просроченные продукты не учитываются.</p></div></div><div className="section-heading"><h2>Готовим из того, что есть <span className="count-chip">{recipes.length}</span></h2></div>{loading ? <div className="empty"><LoaderCircle className="spin"/><p>Подбираем рецепты…</p></div> : recipes.length ? <div className="recipe-grid">{recipes.map(r => <RecipeCard key={r.id} recipe={r} onOpen={() => setSelected(r)}/>)}</div> : <div className="empty panel"><span className="empty-icon"><CookingPot size={36}/></span><h3>Пока нет рецептов из всех имеющихся продуктов</h3><p>Для блинов добавьте муку, яйца и молоко с актуальными сроками.</p><button className="button primary" onClick={() => navigate('products')}>Вернуться к запасам<ArrowRight size={17}/></button></div>}</>}
    {page === 'shopping' && <section className="panel shopping-panel"><div className="section-heading"><h2>К следующему походу в магазин</h2><span className="count-chip">{shopping.filter(i => !i.checked).length} осталось</span></div><form className="add-shopping" onSubmit={e => { e.preventDefault(); if (!newItem.trim()) return; setShopping([...shopping,{ id: Date.now(), name: newItem.trim(), quantity: '1 шт.', checked: false }]); setNewItem('') }}><input aria-label="Новая покупка" placeholder="Что нужно купить?" maxLength={120} value={newItem} onChange={e => setNewItem(e.target.value)}/><button className="button primary" type="submit"><Plus size={17}/>Добавить</button></form>{shopping.map(item => <div className={`shopping-row ${item.checked ? 'checked' : ''}`} key={item.id}><button className="checkbox" aria-label={`${item.checked ? 'Вернуть в список' : 'Куплено'}: ${item.name}`} aria-pressed={item.checked} onClick={() => setShopping(shopping.map(i => i.id === item.id ? { ...i, checked: !i.checked } : i))}>{item.checked && <Check size={15}/>}</button><FoodPhoto name={item.name}/><strong>{item.name}</strong><input className="quantity-input" aria-label={`Количество: ${item.name}`} value={item.quantity} maxLength={30} onChange={e => setShopping(shopping.map(i => i.id === item.id ? { ...i, quantity: e.target.value } : i))}/><button className="icon-button" aria-label={`Убрать ${item.name}`} onClick={() => setShopping(shopping.filter(i => i.id !== item.id))}><Trash2 size={17}/></button></div>)}{!shopping.length && <div className="empty"><ShoppingBasket size={34}/><h3>Список пока пуст</h3><p>Добавьте покупку в поле выше.</p></div>}<div className="shopping-footer"><span><Leaf size={16}/>Проверьте запасы перед покупкой</span></div></section>}
    {page === 'favorites' && <><div className="section-heading"><h2>Сохранённые рецепты</h2></div>{favorites.length ? <div className="recipe-grid">{favorites.map(r => <RecipeCard key={r.id} recipe={r} favorite onOpen={() => setSelected(r)} onRemove={() => setFavorites(favorites.filter(f => f.id !== r.id))}/>)}</div> : <div className="empty panel"><Heart size={35}/><h3>Коллекция пока пуста</h3><p>Здесь появятся сохранённые рецепты.</p></div>}</>}
    {page === 'notifications' && <><section className="panel"><div className="section-heading"><h2>Сначала используйте эти продукты</h2><button className="text-button" onClick={() => setReadNotices(!readNotices)}><CheckCheck size={17}/>{readNotices ? 'Показать непрочитанными' : 'Всё прочитано'}</button></div>{[{ name: 'Творог', text: 'Срок годности заканчивается завтра.' },{ name: 'Молоко', text: 'Срок годности заканчивается через 2 дня.' }].map(n => <div className={`notice-row ${readNotices ? 'read' : ''}`} key={n.name}><FoodPhoto name={n.name}/><div><strong>{n.name}</strong><p>{n.text}</p><small>Сегодня</small></div>{!readNotices && <span className="unread-dot"/>}</div>)}</section><section className="panel notification-settings"><div><h3>Напоминания по почте</h3><p>За 2 дня и за 1 день до окончания срока годности.</p><small>Демонстрация настройки. Письма не отправляются.</small></div><button role="switch" aria-label="Напоминания по почте (демо)" aria-checked={emailEnabled} className={`switch ${emailEnabled ? 'on' : ''}`} onClick={() => setEmailEnabled(!emailEnabled)}><span/></button></section></>}
    <footer className="page-footer"><span>Умный холодильник · MVP</span></footer></main></div>
    {draft && <Modal title={draft.gtin ? 'Продукт по коду' : 'Добавить продукт'} onClose={() => { if (!saving) setDraft(null) }}><form onSubmit={e => void save(e)} noValidate><p className="modal-description">{draft.gtin ? 'Проверьте данные и укажите срок годности с упаковки.' : 'Укажите название и срок годности с упаковки.'}</p>{draft.gtin && <div className="gtin-tag"><ScanLine size={16}/>GTIN: {draft.gtin}</div>}<label className="field">Название <span>*</span><input autoFocus value={draft.name} maxLength={120} placeholder="Например, молоко" aria-invalid={!!fields.name} aria-describedby={fields.name ? 'name-error' : undefined} onChange={e => setDraft({ ...draft, name: e.target.value })}/>{fields.name && <small id="name-error" className="field-error">{fields.name}</small>}</label><label className="field">Описание<input value={draft.description} maxLength={500} placeholder="Жирность, объём или заметка" onChange={e => setDraft({ ...draft, description: e.target.value })}/>{fields.description && <small className="field-error">{fields.description}</small>}</label><label className="field">Годен до <span>*</span><input type="date" value={draft.expiresAt} aria-invalid={!!fields.expiresAt} aria-describedby={fields.expiresAt ? 'date-error' : undefined} onChange={e => setDraft({ ...draft, expiresAt: e.target.value })}/>{fields.expiresAt && <small id="date-error" className="field-error">{fields.expiresAt}</small>}</label><div className="form-note"><CalendarDays size={17}/>Дата включительная: продукт годен и в указанный день.</div>{formError && <p className="field-error" role="alert">{formError}</p>}<div className="modal-actions"><button type="button" className="button secondary" disabled={saving} onClick={() => setDraft(null)}>Отмена</button><button className="button primary" disabled={saving}>{saving ? <LoaderCircle size={17} className="spin"/> : <Plus size={17}/>} {saving ? 'Сохраняем…' : 'Сохранить продукт'}</button></div></form></Modal>}
    {selected && <Modal title={selected.name} onClose={() => setSelected(null)}><div className="recipe-detail-hero"><FoodPhoto name={selected.name} recipeId={selected.id} className="recipe-detail-photo"/><p><Clock3 size={16}/>{selected.minutes} минут</p></div><p className="modal-description">{selected.description}</p><h3>Ингредиенты</h3><div className="ingredients">{selected.ingredients.map(i => <span key={i}><Check size={14}/>{i}</span>)}</div><h3>Как приготовить</h3><ol className="steps">{selected.steps.map((step,i) => <li key={step}><span>{i+1}</span><p>{step}</p></li>)}</ol><button className="button primary full-width" onClick={() => setSelected(null)}>Закрыть рецепт</button></Modal>}
    {help && <Modal title="Всё под рукой" onClose={() => setHelp(false)}><div className="help-steps"><p><strong>1. Добавьте продукты.</strong> Вручную или по чёткому фото кода «Честный знак» на упаковке.</p><p><strong>2. Укажите дату с упаковки.</strong> Ближайшие сроки будут в начале списка, просроченные — в конце.</p><p><strong>3. Выберите рецепт.</strong> Покажем блюда, для которых есть все непросроченные ингредиенты.</p><p className="form-note">Список покупок, избранное и напоминания — демонстрационные экраны будущих возможностей.</p></div><button className="button primary full-width" onClick={() => setHelp(false)}>Начнём</button></Modal>}
    {deleting && <Modal title="Убрать из холодильника?" onClose={() => { if (!deleteBusy) setDeleting(null) }}><p className="modal-description">Продукт «{deleting.name}» будет удалён из запасов. Список рецептов обновится.</p>{deleteError && <p className="field-error" role="alert">{deleteError}</p>}<div className="modal-actions"><button className="button secondary" disabled={deleteBusy} onClick={() => setDeleting(null)}>Оставить</button><button className="button danger" disabled={deleteBusy} onClick={() => void removeProduct()}>{deleteBusy ? <LoaderCircle size={17} className="spin"/> : <Trash2 size={17}/>} {deleteBusy ? 'Удаляем…' : 'Удалить продукт'}</button></div></Modal>}
    {toast && <div className="toast" role="status"><Check size={18}/>{toast}<button className="icon-button" aria-label="Скрыть уведомление" onClick={() => setToast('')}><X size={16}/></button></div>}
  </div>
}
