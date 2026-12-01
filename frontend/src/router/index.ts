import { createRouter, createWebHistory } from 'vue-router'
import ViewList from '../components/views/List.vue'
import ViewShow from '../components/views/Show.vue'
import Register from '../components/users/Register.vue'
import Login from '../components/users/Login.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', name: 'ViewList', component: ViewList },
    { path: '/views/:id', name: 'ViewShow', component: ViewShow },
    { path: '/register', name: 'Register', component: Register },
    { path: '/login', name: 'Login', component: Login },
  ],
})

export default router
