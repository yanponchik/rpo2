export default function ModalFormFields({ modal: m, setModal, tab, isAdmin }) {
  if (!m.open) return null
  if (tab === 'users' || (tab === 'profile' && m.mode === 'edit' && m.item && 'login' in m.item)) {
    const u = m.item
    return (
      <>
        <div className="field">
          <label>Логин</label>
          <input value={u.login || ''} onChange={(e) => setModal({ ...m, item: { ...u, login: e.target.value } })} />
        </div>
        <div className="field">
          <label>Пароль {m.mode === 'edit' ? '(пусто — не менять)' : ''}</label>
          <input
            type="password"
            value={u.password || ''}
            onChange={(e) => setModal({ ...m, item: { ...u, password: e.target.value } })}
          />
        </div>
        {isAdmin && (
          <div className="field">
            <label>
              <input
                type="checkbox"
                checked={!!u.is_admin}
                onChange={(e) => setModal({ ...m, item: { ...u, is_admin: e.target.checked } })}
              />{' '}
              Администратор
            </label>
          </div>
        )}
      </>
    )
  }
  if (tab === 'cards') {
    const c = m.item
    return (
      <>
        <div className="grid2">
          <div className="field">
            <label>UID карты</label>
            <input value={c.card_number ?? ''} onChange={(e) => setModal({ ...m, item: { ...c, card_number: e.target.value } })} />
          </div>
          <div className="field">
            <label>Баланс</label>
            <input value={c.balance ?? ''} onChange={(e) => setModal({ ...m, item: { ...c, balance: e.target.value } })} />
          </div>
        </div>
        <div className="field">
          <label>
            <input type="checkbox" checked={!!c.blocked} onChange={(e) => setModal({ ...m, item: { ...c, blocked: e.target.checked } })} />{' '}
            Заблокирована
          </label>
        </div>
        <div className="field">
          <label>Владелец</label>
          <input value={c.owner_name || ''} onChange={(e) => setModal({ ...m, item: { ...c, owner_name: e.target.value } })} />
        </div>
        <div className="field">
          <label>key_id</label>
          <input value={c.key_id ?? ''} onChange={(e) => setModal({ ...m, item: { ...c, key_id: e.target.value } })} />
        </div>
        {isAdmin && (
          <div className="field">
            <label>user_id (владелец)</label>
            <input value={c.user_id ?? ''} onChange={(e) => setModal({ ...m, item: { ...c, user_id: e.target.value } })} />
          </div>
        )}
      </>
    )
  }
  if (tab === 'keys') {
    const k = m.item
    return (
      <>
        <div className="field">
          <label>Значение ключа (12 hex символов)</label>
          <input value={k.key_value || ''} onChange={(e) => setModal({ ...m, item: { ...k, key_value: e.target.value } })} />
        </div>
        <div className="grid2">
          <div className="field">
            <label>Тип ключа</label>
            <input value={k.key_type || 'B'} onChange={(e) => setModal({ ...m, item: { ...k, key_type: e.target.value } })} />
          </div>
          <div className="field">
            <label>Сектор</label>
            <input value={k.sector ?? 1} onChange={(e) => setModal({ ...m, item: { ...k, sector: e.target.value } })} />
          </div>
        </div>
        <div className="field">
          <label>Описание</label>
          <input value={k.description || ''} onChange={(e) => setModal({ ...m, item: { ...k, description: e.target.value } })} />
        </div>
      </>
    )
  }
  if (tab === 'terminals') {
    const t = m.item
    return (
      <>
        <div className="field">
          <label>Серийный номер (число)</label>
          <input value={t.serial_number ?? ''} onChange={(e) => setModal({ ...m, item: { ...t, serial_number: e.target.value } })} />
        </div>
        <div className="field">
          <label>Адрес</label>
          <input value={t.address || ''} onChange={(e) => setModal({ ...m, item: { ...t, address: e.target.value } })} />
        </div>
        <div className="field">
          <label>Название</label>
          <input value={t.name || ''} onChange={(e) => setModal({ ...m, item: { ...t, name: e.target.value } })} />
        </div>
      </>
    )
  }
  if (tab === 'transactions') {
    const t = m.item
    return (
      <>
        <div className="grid2">
          <div className="field">
            <label>Сумма</label>
            <input value={t.amount ?? ''} onChange={(e) => setModal({ ...m, item: { ...t, amount: e.target.value } })} />
          </div>
          <div className="field">
            <label>Терминал (id)</label>
            <input value={t.terminal_id ?? ''} onChange={(e) => setModal({ ...m, item: { ...t, terminal_id: e.target.value } })} />
          </div>
        </div>
        <div className="field">
          <label>UID карты</label>
          <input
            value={t.card_number ?? ''}
            onChange={(e) => setModal({ ...m, item: { ...t, card_number: e.target.value, card_id: '' } })}
            placeholder="E2647E05"
          />
        </div>
        <p className="muted" style={{ margin: '0 0 0.5rem', fontSize: '0.8rem' }}>
          Списание: отрицательная сумма (например -100). Пополнение: положительная (300). Терминал: 1, 2 или 3.
        </p>
        <div className="field">
          <label>Или id карты</label>
          <input
            value={t.card_id ?? ''}
            onChange={(e) => setModal({ ...m, item: { ...t, card_id: e.target.value, card_number: '' } })}
          />
        </div>
      </>
    )
  }
  if (tab === 'authorize') {
    const t = m.item
    return (
      <>
        <div className="field">
          <label>UID карты</label>
          <input value={t.card_number || ''} onChange={(e) => setModal({ ...m, item: { ...t, card_number: e.target.value } })} />
        </div>
        <div className="field">
          <label>Сумма</label>
          <input value={t.amount ?? ''} onChange={(e) => setModal({ ...m, item: { ...t, amount: e.target.value } })} />
        </div>
      </>
    )
  }
  return null
}
