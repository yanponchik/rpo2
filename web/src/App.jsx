import useDashboard from './hooks/useDashboard.js'
import Modal from './components/Modal.jsx'
import LoginScreen from './components/LoginScreen.jsx'
import MainPanel from './components/MainPanel.jsx'
import ModalFormFields from './components/ModalFormFields.jsx'

function navBtn(activeTab, setTab, id, label) {
  return (
    <button key={id} type="button" className={activeTab === id ? 'active' : ''} onClick={() => setTab(id)}>
      {label}
    </button>
  )
}

export default function App() {
  const d = useDashboard()

  if (!d.token || !d.user) { // если нет токена и юзера то показывает основной интерфейс
    return (
      <LoginScreen
        login={d.login}
        setLogin={d.setLogin}
        password={d.password}
        setPassword={d.setPassword}
        loginHint={d.loginHint}
        setLoginHint={d.setLoginHint}
        err={d.err}
        onLogin={d.doLogin}
      />
    )
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <h1>TRANSPORT CARD</h1>
        {navBtn(d.tab, d.setTab, 'profile', 'Профиль')}
        {navBtn(d.tab, d.setTab, 'cards', 'Карты')}
        {navBtn(d.tab, d.setTab, 'transactions', 'Транзакции')}
        {navBtn(d.tab, d.setTab, 'authorize', 'Платёж (терминал)')}
        {navBtn(d.tab, d.setTab, 'terminals', 'Терминалы')}
        {navBtn(d.tab, d.setTab, 'keys', 'Ключи')}
        {d.isAdmin && <>{navBtn(d.tab, d.setTab, 'users', 'Пользователи')}</>}
        <div style={{ flex: 1 }} />
        <button type="button" className="btn btn-ghost" onClick={d.logout}>
          Выйти
        </button>
        <p className="muted" style={{ marginTop: '0.75rem', fontSize: '0.72rem' }}>
          API: {(import.meta.env.VITE_API_BASE || '/api/v1') + '…'}
        </p>
      </aside>
      <main className="main">
        <MainPanel
          tab={d.tab}
          user={d.user}
          err={d.err}
          rows={d.rows}
          loading={d.loading}
          isAdmin={d.isAdmin}
          setModal={d.setModal}
          openCreate={d.openCreate}
          openEdit={d.openEdit}
          delByTab={d.delByTab}
        />
      </main>

      <Modal
        open={d.modal.open}
        title={
          d.modal.mode === 'create' ? 'Создание' : d.tab === 'authorize' ? 'Авторизация платежа' : 'Редактирование'
        }
        onClose={d.closeModal}
        onSave={d.saveModal}
        saveLabel={d.tab === 'authorize' ? 'Проверить' : 'Сохранить'}
      >
        {d.err && d.modal.open && <div className="error">{d.err}</div>}
        <ModalFormFields modal={d.modal} setModal={d.setModal} tab={d.tab} isAdmin={d.isAdmin} />
      </Modal>
    </div>
  )
}
