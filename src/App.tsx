import React, { useEffect, useState } from 'react';

interface Product {
  id: number;
  name: string;
  quantity: number;
  unit: string;
  expires_at: string;
  days_left: number;
}

interface IngredientReq {
  name: string;
  qty: number;
  unit: string;
}

interface RecipeMatch {
  id: number;
  title: string;
  description: string;
  cooking_minutes: number;
  matched_count: number;
  total_count: number;
  match_percent: number;
  uses_expiring_soon: boolean;
  ingredients: IngredientReq[];
  missing_ingredients: IngredientReq[];
}

interface ShoppingItem {
  id: number;
  name: string;
  quantity: number;
  unit: string;
  is_bought: boolean;
}

const API_BASE = import.meta.env.VITE_API_URL || '';

export default function App() {
  const [tab, setTab] = useState<'fridge' | 'recipes' | 'shopping'>('fridge');
  const [products, setProducts] = useState<Product[]>([]);
  const [recipes, setRecipes] = useState<RecipeMatch[]>([]);
  const [shopping, setShopping] = useState<ShoppingItem[]>([]);
  const [toast, setToast] = useState<string>('');

  // Форма продукта
  const [name, setName] = useState('');
  const [quantity, setQuantity] = useState('1');
  const [unit, setUnit] = useState('шт');
  const [expiresAt, setExpiresAt] = useState(() => {
    const d = new Date();
    d.setDate(d.getDate() + 5);
    return d.toISOString().slice(0, 10);
  });

  // Форма покупки
  const [shopName, setShopName] = useState('');
  const [shopQty, setShopQty] = useState('1');
  const [shopUnit, setShopUnit] = useState('шт');

  const showToast = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(''), 3000);
  };

  const loadAll = async () => {
    try {
      const [pRes, rRes, sRes] = await Promise.all([
        fetch(`${API_BASE}/api/products`),
        fetch(`${API_BASE}/api/recipes/match`),
        fetch(`${API_BASE}/api/shopping-list`),
      ]);
      if (pRes.ok) setProducts(await pRes.json());
      if (rRes.ok) setRecipes(await rRes.json());
      if (sRes.ok) setShopping(await sRes.json());
    } catch (e) {
      console.error('Ошибка загрузки данных:', e);
    }
  };

  useEffect(() => {
    loadAll();
  }, []);

  const addProduct = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;
    await fetch(`${API_BASE}/api/products`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: name.trim(),
        quantity: parseFloat(quantity) || 1,
        unit,
        expires_at: expiresAt,
      }),
    });
    setName('');
    setQuantity('1');
    showToast('Продукт добавлен в холодильник');
    loadAll();
  };

  const deleteProduct = async (id: number) => {
    await fetch(`${API_BASE}/api/products/${id}`, { method: 'DELETE' });
    showToast('Продукт удален');
    loadAll();
  };

  const cookRecipe = async (recipe: RecipeMatch) => {
    await fetch(`${API_BASE}/api/recipes/${recipe.id}/cook`, { method: 'POST' });
    showToast(`Приготовлено: «${recipe.title}». Продукты списаны!`);
    loadAll();
  };

  const addMissingToShopping = async (missing: IngredientReq[]) => {
    await fetch(`${API_BASE}/api/shopping-list`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(
        missing.map((m) => ({ name: m.name, quantity: m.qty, unit: m.unit }))
      ),
    });
    showToast(`Добавлено в покупки: ${missing.length} поз.`);
    loadAll();
  };

  const addCustomShopping = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!shopName.trim()) return;
    await fetch(`${API_BASE}/api/shopping-list`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify([
        { name: shopName.trim(), quantity: parseFloat(shopQty) || 1, unit: shopUnit },
      ]),
    });
    setShopName('');
    setShopQty('1');
    loadAll();
  };

  const toggleShopping = async (id: number) => {
    await fetch(`${API_BASE}/api/shopping-list/${id}`, { method: 'PATCH' });
    loadAll();
  };

  const moveBoughtToFridge = async () => {
    await fetch(`${API_BASE}/api/shopping-list/move-to-fridge`, { method: 'POST' });
    showToast('Купленные продукты перенесены в холодильник!');
    loadAll();
  };

  const getExpiryBadge = (days: number) => {
    if (days < 0) return <span className="badge badge-danger">Просрочено</span>;
    if (days <= 2) return <span className="badge badge-warn">Осталось {days} дн.</span>;
    return <span className="badge badge-ok">Свежий ({days} дн.)</span>;
  };

  return (
    <div className="container">
      <header className="header">
        <div>
          <h1>FridgeChef</h1>
          <p className="subtitle">Умный холодильник и подбор рецептов</p>
        </div>
        <nav className="tabs">
          <button
            className={tab === 'fridge' ? 'active' : ''}
            onClick={() => setTab('fridge')}
          >
            Холодильник ({products.length})
          </button>
          <button
            className={tab === 'recipes' ? 'active' : ''}
            onClick={() => setTab('recipes')}
          >
            Рецепты ({recipes.length})
          </button>
          <button
            className={tab === 'shopping' ? 'active' : ''}
            onClick={() => setTab('shopping')}
          >
            Покупки ({shopping.filter((s) => !s.is_bought).length})
          </button>
        </nav>
      </header>

      {toast && <div className="toast">{toast}</div>}

      {tab === 'fridge' && (
        <section>
          <form className="card form-row" onSubmit={addProduct}>
            <input
              type="text"
              placeholder="Название (например, Яйца)"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
            <input
              type="number"
              step="any"
              min="0.1"
              value={quantity}
              onChange={(e) => setQuantity(e.target.value)}
              required
            />
            <select value={unit} onChange={(e) => setUnit(e.target.value)}>
              <option value="шт">шт</option>
              <option value="г">г</option>
              <option value="мл">мл</option>
              <option value="уп">уп</option>
            </select>
            <input
              type="date"
              value={expiresAt}
              onChange={(e) => setExpiresAt(e.target.value)}
              required
            />
            <button type="submit" className="btn-primary">
              + Добавить
            </button>
          </form>

          <div className="grid">
            {products.map((p) => (
              <div key={p.id} className="card product-card">
                <div>
                  <h3>{p.name}</h3>
                  <p className="muted">
                    {p.quantity} {p.unit} • Годен до {p.expires_at}
                  </p>
                </div>
                <div className="card-actions">
                  {getExpiryBadge(p.days_left)}
                  <button
                    className="btn-icon"
                    title="Удалить"
                    onClick={() => deleteProduct(p.id)}
                  >
                    ✕
                  </button>
                </div>
              </div>
            ))}
          </div>
        </section>
      )}

      {tab === 'recipes' && (
        <section className="grid">
          {recipes.map((r) => (
            <div key={r.id} className="card recipe-card">
              <div className="recipe-header">
                <h3>{r.title}</h3>
                <span className="muted">⏱ {r.cooking_minutes} мин</span>
              </div>

              <div className="progress-wrap">
                <div className="progress-labels">
                  <span>
                    Совпадение: {r.matched_count} из {r.total_count} ({r.match_percent}%)
                  </span>
                  {r.uses_expiring_soon && (
                    <span className="badge badge-warn">Спасает продукты!</span>
                  )}
                </div>
                <div className="progress-bar">
                  <div
                    className="progress-fill"
                    style={{ width: `${r.match_percent}%` }}
                  />
                </div>
              </div>

              <p className="recipe-desc">{r.description}</p>

              <div className="ingredients-box">
                <strong>Ингредиенты:</strong>
                <ul>
                  {r.ingredients.map((ing, idx) => {
                    const isMissing = r.missing_ingredients.some(
                      (m) => m.name.toLowerCase() === ing.name.toLowerCase()
                    );
                    return (
                      <li key={idx} className={isMissing ? 'ing-missing' : 'ing-ok'}>
                        {ing.name} — {ing.qty} {ing.unit}{' '}
                        {isMissing ? '(не хватает)' : '✓'}
                      </li>
                    );
                  })}
                </ul>
              </div>

              <div className="recipe-actions">
                {r.missing_ingredients.length > 0 && (
                  <button
                    className="btn-secondary"
                    onClick={() => addMissingToShopping(r.missing_ingredients)}
                  >
                    + В покупки ({r.missing_ingredients.length})
                  </button>
                )}
                <button
                  className="btn-primary"
                  disabled={r.matched_count === 0}
                  onClick={() => cookRecipe(r)}
                >
                  Приготовить и списать
                </button>
              </div>
            </div>
          ))}
        </section>
      )}

      {tab === 'shopping' && (
        <section>
          <form className="card form-row" onSubmit={addCustomShopping}>
            <input
              type="text"
              placeholder="Что купить?"
              value={shopName}
              onChange={(e) => setShopName(e.target.value)}
              required
            />
            <input
              type="number"
              step="any"
              min="0.1"
              value={shopQty}
              onChange={(e) => setShopQty(e.target.value)}
              required
            />
            <select value={shopUnit} onChange={(e) => setShopUnit(e.target.value)}>
              <option value="шт">шт</option>
              <option value="г">г</option>
              <option value="мл">мл</option>
            </select>
            <button type="submit" className="btn-primary">
              + В список
            </button>
          </form>

          {shopping.some((s) => s.is_bought) && (
            <div className="move-bar">
              <button className="btn-primary" onClick={moveBoughtToFridge}>
                Перенести купленное в холодильник →
              </button>
            </div>
          )}

          <div className="card">
            {shopping.length === 0 ? (
              <p className="muted">Список покупок пуст.</p>
            ) : (
              <ul className="shopping-list">
                {shopping.map((item) => (
                  <li
                    key={item.id}
                    className={item.is_bought ? 'bought' : ''}
                    onClick={() => toggleShopping(item.id)}
                  >
                    <input
                      type="checkbox"
                      checked={item.is_bought}
                      onChange={() => {}}
                    />
                    <span>
                      {item.name} — {item.quantity} {item.unit}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>
      )}
    </div>
  );
}