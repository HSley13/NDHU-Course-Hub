import { lazy } from 'react'
import { Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import { Empty } from './components/ui'
import { useTranslation } from 'react-i18next'
import HomePage from './pages/HomePage'

// Each page loads on first visit, so the initial download stays small
// (the Markdown renderer, for example, is only needed on board pages).
const LoginPage = lazy(() => import('./pages/LoginPage'))
const RegisterPage = lazy(() => import('./pages/RegisterPage'))
const CoursesPage = lazy(() => import('./pages/CoursesPage'))
const CourseDetailPage = lazy(() => import('./pages/CourseDetailPage'))
const ProgressPage = lazy(() => import('./pages/ProgressPage'))
const ProfilePage = lazy(() => import('./pages/ProfilePage'))
const SavedPage = lazy(() => import('./pages/SavedPage'))
const ModerationPage = lazy(() => import('./pages/ModerationPage'))
const PostPage = lazy(() => import('./pages/PostPage'))
const NewPostPage = lazy(() => import('./pages/NewPostPage'))
const BoardPage = lazy(() => import('./pages/BoardPage'))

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
