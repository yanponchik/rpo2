import { useState, useEffect, useCallback } from 'react'
import { api, setToken, getToken } from '../api.js'

export default function useDashboard() {
  const [token, setTok] = useState(() => getToken()) //состояние хранит токен
  const [user, setUser] = useState(null) // по дефолту user - null
  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')
  const [loginHint, setLoginHint] = useState('participant') // сохр роль по дефолту участник
  const [err, setErr] = useState('')
  const [tab, setTab] = useState('profile') // начальная вкладка profile
  const [rows, setRows] = useState([])
  const [loading, setLoading] = useState(false) 
  const [modal, setModal] = useState({ open: false, mode: '', item: null })

  const isAdmin = user?.is_admin
 
  //восстановить пользователя по токену
  const refreshMe = useCallback(async () => {
    if (!getToken()) return
    const me = await api('/auth/me')
    setUser(me)
  }, [])

  // запускается после загрузки компонента
  useEffect(() => {
    if (token) refreshMe().catch(() => setTok(null))
  }, [token, refreshMe])
  
  // загрузка списка данных для таблиц с разных вкладок
  // useCallBack запоминает функцию (ссылку на нее) и не пересоздает ее при каждом рендере

  const loadList = useCallback(async (path) => {
    setLoading(true)
    setErr('')
    try {
      const data = await api(path)
      setRows(Array.isArray(data) ? data : [])
    } catch (e) {
      setErr(e.message || String(e))
      setRows([])
    } finally {
      setLoading(false)
    }
  }, [])

  // загрузка списка данных для таблиц с разных вкладок
  useEffect(() => {
    if (!token || !user) return
    const map = {
      users: '/users',
      cards: '/cards',
      keys: '/keys',
      terminals: '/terminals',
      transactions: '/transactions',
    }
    if (map[tab]) loadList(map[tab])
  }, [tab, token, user, loadList])

  useEffect(() => {
    if (!token || !user) return
    const map = {
      cards: '/cards',
      terminals: '/terminals',
      transactions: '/transactions',
    }
    const path = map[tab]
    if (!path) return
    const timer = setInterval(() => loadList(path), 5000)
    return () => clearInterval(timer)
  }, [tab, token, user, loadList])

  const doLogin = async () => { // когда нажали на кнопку войти срабатывает эта функция
    setErr('')
    try {
      const res = await api('/auth/login', {
        method: 'POST',
        body: { login, password },
      })
      setToken(res.token) //кладем токен в localStorage
      setTok(res.token) //кладем токен в state
      setUser(res.user) //кладем юзера в state
      setTab(res.user?.is_admin ? 'users' : 'profile') //выбираем базовую вкладку profile
    } catch (e) {
      setErr(e.message || 'Ошибка входа') //кладем ошибку в state
    }
  }

  const logout = () => {
    setToken(null)
    setTok(null)
    setUser(null)
    setRows([])
    setTab('profile')
  }

  const openCreate = () => {
    const defaults =
      tab === 'transactions'
        ? { amount: '', terminal_id: '1', card_number: '', card_id: '' }
        : {}
    setModal({ open: true, mode: 'create', item: defaults })
  }
  const openEdit = (item) => setModal({ open: true, mode: 'edit', item: { ...item } })
  const closeModal = () => {
    setErr('')
    setModal({ open: false, mode: '', item: null })
  }

  const saveUser = async () => {
    const u = modal.item
    if (modal.mode === 'create') {
      await api('/users', { method: 'POST', body: { login: u.login, password: u.password, is_admin: !!u.is_admin } })
    } else {
      await api(`/users/${u.id}`, {
        method: 'PUT',
        body: { login: u.login, password: u.password || '', is_admin: !!u.is_admin },
      })
    }
    closeModal()
    loadList('/users')
  }

  const delUser = async (id) => {
    if (!confirm('Удалить пользователя?')) return
    await api(`/users/${id}`, { method: 'DELETE' })
    loadList('/users')
  }

  const saveCard = async () => {
    const c = modal.item //значения заполнение в modal лежат тут 
    const body = {
      card_number: String(c.card_number || '').trim(),
      balance: Number(c.balance) || 0,
      blocked: !!c.blocked,
      owner_name: c.owner_name || '',
      key_id: Number(c.key_id) || 0,
    } // заполняем body данными из modal
    if (isAdmin) {
      const uid = Number(c.user_id)
      if (uid > 0) body.user_id = uid // если пользователь админ, то заполняем user_id
    }
    if (modal.mode === 'create') await api('/cards', { method: 'POST', body }) // если режим создания, то создаем карту
    else await api(`/cards/${c.id}`, { method: 'PUT', body: { ...body, id: c.id } }) // если режим редактирования, то обновляем карту
    closeModal() // закрываем modal
    loadList('/cards') // загружаем список карт
  }

  const delCard = async (id) => {
    if (!confirm('Удалить карту?')) return
    await api(`/cards/${id}`, { method: 'DELETE' })
    loadList('/cards')
  }

  const saveKey = async () => {
    const k = modal.item
    const body = {
      key_value: String(k.key_value || '').trim(),
      key_type: String(k.key_type || 'B').trim().toUpperCase(),
      sector: Number(k.sector) || 1,
      description: k.description || '',
    }
    if (modal.mode === 'create') await api('/keys', { method: 'POST', body })
    else await api(`/keys/${k.id}`, { method: 'PUT', body: { ...body, id: k.id } })
    closeModal()
    loadList('/keys')
  }

  const delKey = async (id) => {
    if (!confirm('Удалить ключ?')) return
    await api(`/keys/${id}`, { method: 'DELETE' })
    loadList('/keys')
  }

  const saveTerminal = async () => {
    const t = modal.item
    const body = {
      serial_number: Number(t.serial_number),
      address: t.address || '',
      name: t.name || '',
    }
    if (modal.mode === 'create') await api('/terminals', { method: 'POST', body })
    else await api(`/terminals/${t.id}`, { method: 'PUT', body: { ...body, id: t.id } })
    closeModal()
    loadList('/terminals')
  }

  const delTerminal = async (id) => {
    if (!confirm('Удалить терминал?')) return
    await api(`/terminals/${id}`, { method: 'DELETE' })
    loadList('/terminals')
  }

  const saveTx = async () => {
    setErr('')
    const t = modal.item
    const amount = Number(t.amount)
    const terminalId = Number(t.terminal_id)
    const cn = String(t.card_number ?? '').trim().toUpperCase()
    const cardId = Number(t.card_id)

    if (!Number.isFinite(amount) || amount === 0) {
      setErr('Укажите сумму: отрицательную для списания (например -100), положительную для пополнения')
      return
    }
    if (!Number.isFinite(terminalId) || terminalId <= 0) {
      setErr('Укажите id терминала (например, 1)')
      return
    }
    if (!cn && (!Number.isFinite(cardId) || cardId <= 0)) {
      setErr('Укажите UID карты (например E2647E05) или id карты')
      return
    }

    const body = { amount, terminal_id: terminalId }
    if (cn) body.card_number = cn
    else body.card_id = cardId

    try {
      if (modal.mode === 'create') await api('/transactions', { method: 'POST', body })
      else await api(`/transactions/${t.id}`, { method: 'PUT', body })
      closeModal()
      loadList('/transactions')
      if (tab === 'cards') loadList('/cards')
    } catch (e) {
      setErr(e.message || 'Не удалось сохранить транзакцию')
    }
  }

  const delTx = async (id) => {
    if (!confirm('Удалить транзакцию?')) return
    await api(`/transactions/${id}`, { method: 'DELETE' })
    loadList('/transactions')
  }

  const doAuthorize = async () => {
    const t = modal.item
    setErr('')
    try {
      const res = await api('/terminal-api/authorize', {
        method: 'POST',
        body: { card_number: String(t.card_number), amount: Number(t.amount) },
      })
      alert(res.authorized ? 'Одобрено: ' + (res.message || '') : 'Отказ: ' + (res.message || ''))
      closeModal()
    } catch (e) {
      setErr(e.message)
    }
  }

  const delByTab = (id) => {
    if (tab === 'users') return delUser(id)
    if (tab === 'cards') return delCard(id)
    if (tab === 'keys') return delKey(id)
    if (tab === 'terminals') return delTerminal(id)
    if (tab === 'transactions') return delTx(id)
  }

  const saveModal = () => {
    if (tab === 'users' || (tab === 'profile' && modal.mode === 'edit')) return saveUser()
    if (tab === 'cards') return saveCard()
    if (tab === 'keys') return saveKey()
    if (tab === 'terminals') return saveTerminal()
    if (tab === 'transactions') return saveTx()
    if (tab === 'authorize') return doAuthorize()
  }

  return {
    token,
    user,
    isAdmin,
    login,
    setLogin,
    password,
    setPassword,
    loginHint,
    setLoginHint,
    err,
    tab,
    setTab,
    rows,
    loading,
    modal,
    setModal,
    doLogin,
    logout,
    openCreate,
    openEdit,
    closeModal,
    saveModal,
    delByTab,
  }
}
