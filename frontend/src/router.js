import { createRouter, createWebHistory } from 'vue-router'
import Login from './views/Login.vue'
import Chat from './views/Chat.vue'
import AuthCallback from './views/AuthCallback.vue'

const routes = [
    { path: '/', component: Login },
    { path: '/chat', component: Chat, meta: { requiresAuth: true } },
    { path: '/auth/callback', component: AuthCallback }
]

const router = createRouter({
    history: createWebHistory(),
    routes
})

router.beforeEach((to, from, next) => {
    const email = localStorage.getItem('user_email')
    if (to.meta.requiresAuth && !email) {
        next('/')
    } else if (to.path === '/' && email) {
        next('/chat')
    } else {
        next()
    }
})

export default router
