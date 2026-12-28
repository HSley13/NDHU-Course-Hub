import React from 'react'
import ReactDOM from 'react-dom/client'
import './styles/index.css'

function App() {
  return <h1 className="p-8 text-2xl font-semibold text-brand-700">NDHU Student Hub</h1>
}

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
)
