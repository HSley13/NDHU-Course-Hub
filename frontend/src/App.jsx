import { Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import { Empty } from './components/ui'
import { useTranslation } from 'react-i18next'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import CoursesPage from './pages/CoursesPage'
import CourseDetailPage from './pages/CourseDetailPage'
import ProgressPage from './pages/ProgressPage'

function NotFound() {
  const { t } = useTranslation()
  return <Empty>{t('common.notFound')}</Empty>
}

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path="/courses" element={<CoursesPage />} />
        <Route path="/courses/:code" element={<CourseDetailPage />} />
        <Route path="/progress" element={<ProgressPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  )
}
