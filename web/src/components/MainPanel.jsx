import DataTable from './DataTable.jsx'

export default function MainPanel({
  tab,
  user,
  err,
  rows,
  loading,
  isAdmin,
  setModal,
  openCreate,
  openEdit,
  delByTab,
}) {
  const profilePanel = () => (
    <div className="panel">
      <h2>Профиль</h2>
      <p>
        ID: {user.id} · Логин: <strong>{user.login}</strong>{' '}
        <span className={'badge ' + (user.is_admin ? 'admin' : '')}>{user.is_admin ? 'админ' : 'участник'}</span>
      </p>
      <button
        type="button"
        className="btn"
        onClick={() => openEdit({ id: user.id, login: user.login, password: '', is_admin: user.is_admin })}
      >
        Изменить мой логин / пароль
      </button>
    </div>
  )

  const dataPanel = (title, showCreate, showTable = true) => (
    <div className="panel">
      <h2>{title}</h2>
      {err && <div className="error">{err}</div>}
      <div className="row-actions">
        {showCreate && (isAdmin || tab === 'transactions') && (
          <button type="button" className="btn btn-primary" onClick={openCreate}>
            + Добавить
          </button>
        )}
        {tab === 'authorize' && (
          <button
            type="button"
            className="btn btn-primary"
            onClick={() => setModal({ open: true, mode: 'create', item: { card_number: '', amount: '' } })}
          >
            Авторизация платежа
          </button>
        )}
      </div>
      {showTable ? (
        <DataTable rows={rows} loading={loading} tab={tab} isAdmin={isAdmin} onEdit={openEdit} onDelete={delByTab} />
      ) : null}
    </div>
  )

  if (tab === 'profile') return profilePanel()
  if (tab === 'authorize')
    return (
      <div className="panel">
        <h2>Терминал — авторизация платежа</h2>
        <p className="muted">POST /terminal-api/authorize</p>
        {err && <div className="error">{err}</div>}
        <button
          type="button"
          className="btn btn-primary"
          onClick={() => setModal({ open: true, mode: 'create', item: { card_number: '', amount: '' } })}
        >
          Проверить карту и сумму
        </button>
      </div>
    )
  if (tab === 'users') return dataPanel('Пользователи', true)
  if (tab === 'cards') return dataPanel('Карты', isAdmin)
  if (tab === 'keys') return dataPanel(isAdmin ? 'Ключи' : 'Ключи (только просмотр)', isAdmin)
  if (tab === 'terminals') return dataPanel(isAdmin ? 'Терминалы' : 'Терминалы (только просмотр)', isAdmin)
  if (tab === 'transactions') return dataPanel('Транзакции', true)
  return null
}
