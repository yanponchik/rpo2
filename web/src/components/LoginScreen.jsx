export default function LoginScreen({
  login,
  setLogin,
  password,
  setPassword,
  loginHint,
  setLoginHint,
  err,
  onLogin,
}) {
  return (
    <div className="login-wrap">
      <div style={{ width: '100%', maxWidth: 520 }}>
        <div className="login-grid" style={{ marginBottom: '1rem' }}>
          <div className="login-card" onMouseEnter={() => setLoginHint('participant')}>
            <h2>Участник</h2>
            <p>Например: user1 / pass1 — просмотр карт, транзакций, ключей, терминалов, платежей.</p>
          </div>
          <div className="login-card" onMouseEnter={() => setLoginHint('admin')}>
            <h2>Администратор</h2>
            <p>Например: admin / admin — просмотр и редактирование данных.</p>
          </div>
        </div>
        <div className="login-card">
          <h2 style={{ marginBottom: '0.25rem' }}>Вход</h2>
          <p className="muted">Подсказка: {loginHint === 'admin' ? 'админ' : 'участник'} (эндпоинт один: POST /auth/login)</p>
          {err && <div className="error">{err}</div>}
          <div className="field">
            <label>Логин</label>
            <input value={login} onChange={(e) => setLogin(e.target.value)} autoComplete="username" />
          </div>
          <div className="field">
            <label>Пароль</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password"
            />
          </div>
          <button type="button" className="btn btn-primary" style={{ width: '100%', marginTop: '0.5rem' }} onClick={onLogin}>
            Войти
          </button>
        </div>
      </div>
    </div>
  )
}
