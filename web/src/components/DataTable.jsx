export default function DataTable({ rows, loading, tab, isAdmin, onEdit, onDelete }) {
  if (loading) return <p className="muted">Загрузка…</p>
  if (!rows.length) return <p className="muted">Нет данных</p>
  const keys = Object.keys(rows[0]).filter((k) => !(tab === 'terminals' && k === 'serial_number'))
  const tableReadOnly = (tab === 'terminals' && !isAdmin) || (tab === 'keys' && !isAdmin)
  const showRowActions = !tableReadOnly
  return (
    <div style={{ overflowX: 'auto' }}>
      <table>
        <thead>
          <tr>
            {keys.map((k) => (
              <th key={k}>{k}</th>
            ))}
            {showRowActions ? <th /> : null}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id}>
              {keys.map((k) => (
                <td key={k}>{typeof row[k] === 'object' ? JSON.stringify(row[k]) : String(row[k])}</td>
              ))}
              {showRowActions ? (
                <td>
                  {!(tab === 'terminals' && !isAdmin) && (
                    <button type="button" className="btn btn-ghost" onClick={() => onEdit(row)}>
                      Изменить
                    </button>
                  )}
                  {isAdmin && (
                    <button type="button" className="btn btn-ghost" onClick={() => onDelete(row.id)}>
                      Удалить
                    </button>
                  )}
                </td>
              ) : null}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
