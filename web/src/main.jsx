import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App.jsx' //импорт главного компонента приложения
import './App.css' //импорт стилей приложения


// приложение app обернутое в React.StrictMode
ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode> 
    <App />
  </React.StrictMode>,
)
