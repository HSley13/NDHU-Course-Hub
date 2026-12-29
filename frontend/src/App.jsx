import { Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import { Empty } from './components/ui'
import { useTranslation } from 'react-i18next'
import HomePage from './pages/HomePage'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import CoursesPage from './pages/CoursesPage'
import CourseDetailPage from './pages/CourseDetailPage'
import ProgressPage from './pages/ProgressPage'
import ProfilePage from './pages/ProfilePage'
import SavedPage from './pages/SavedPage'
import ModerationPage from './pages/ModerationPage'
import PostPage from './pages/PostPage'
import NewPostPage from './pages/NewPostPage'
import BoardPage from './pages/BoardPage'

function NotFound() {
  const { t } = useTranslation()
  return <Empty>{t('common.notFound')}</Empty>
}

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<HomePage />} />
        <Route path="/courses" element={<CoursesPage />} />
        <Route path="/courses/:code" element={<CourseDetailPage />} />
        <Route path="/progress" element={<ProgressPage />} />
        <Route path="/board" element={<BoardPage />} />
        <Route path="/board/new" element={<NewPostPage />} />
        <Route path="/board/:id" element={<PostPage />} />
        <Route path="/profile" element={<ProfilePage />} />
        <Route path="/saved" element={<SavedPage />} />
        <Route path="/moderation" element={<ModerationPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  )
}
