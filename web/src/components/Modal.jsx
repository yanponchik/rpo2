export default function Modal({ open, title, children, onClose, onSave, saveLabel = 'Сохранить' }) {
  if (!open) return null
  return (
    <div className="modal-back" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h3>{title}</h3>
        {children}
        <div className="modal-actions">
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Отмена
          </button>
          {onSave && (
            <button type="button" className="btn btn-primary" onClick={onSave}>
              {saveLabel}
            </button>
          )}
        </div>
      </div>
    </div>
  )
}
