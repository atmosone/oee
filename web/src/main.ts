if (!Array.prototype.toSorted) {
  Array.prototype.toSorted = function <T>(this: T[], compareFn?: (a: T, b: T) => number): T[] {
    return [...this].sort(compareFn)
  }
}

import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import { createApp } from 'vue'
import App from './App.vue'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

import { createRouter, createWebHistory } from 'vue-router'
import { createPinia } from 'pinia'

const pinia = createPinia()

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/", 
      component: () => import('@/screens/Home.vue')
    },
    {
      path: "/workshift/:equipment_id",
      component: () => import('@/screens/Workshift.vue')
    },
    {
      path: "/qualification",
      component: () => import('@/screens/Qualification.vue'),
    },
    {
      path: "/analytics",
      component: () => import('@/screens/Analytics.vue'),
    },
  ],
})

const vuetify = createVuetify({
    components,
    directives,
    theme: {
      defaultTheme: 'dark',
    },
})

const app = createApp(App)
app.use(pinia)
app.use(router)
app.use(vuetify)
app.mount('#app')
