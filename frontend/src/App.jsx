import { Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import { Empty } from './components/ui'
import { useTranslation } from 'react-i18next'

function NotFound() {
  const { t } = useTranslation()
  return <Empty>{t('common.notFound')}</Empty>
}

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  )
}
