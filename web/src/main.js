import Vue from 'vue'

import Cookies from 'js-cookie'

import 'normalize.css/normalize.css' // a modern alternative to CSS resets

import Element from 'element-ui'
import './styles/element-variables.scss'
// import enLang from 'element-ui/lib/locale/lang/en'// 如果使用中文语言包请默认支持，无需额外引入，请删除该依赖

import '@/styles/index.scss' // global css

import App from './App'
import store from './store'
import router from './router'

import './icons' // icon
import './permission' // permission control
import './utils/error-log' // error log
import { initTokenManager } from './utils/token-manager' // token manager

import * as filters from './filters' // global filters

import Pagination from '@/components/Pagination'

Vue.use(Element, {
  size: Cookies.get('size') || 'medium' // set element-ui default size
  // locale: enLang // 如果使用中文，无需设置，请删除
})

// register global utility filters
Object.keys(filters).forEach(key => {
  Vue.filter(key, filters[key])
})

// 全局组件挂载
Vue.component('Pagination', Pagination)

Vue.prototype.msgSuccess = function(msg) {
  this.$message({ showClose: true, message: msg, type: 'success' })
}

Vue.config.productionTip = false

// 添加token过期检查
Vue.prototype.$checkTokenExpiry = function() {
  const token = this.$store.getters.token
  if (token) {
    try {
      const payload = JSON.parse(atob(token.split('.')[1]))
      const currentTime = Math.floor(Date.now() / 1000)
      if (payload.exp && payload.exp < currentTime) {
        // token已过期，清除并跳转到登录页
        this.$store.dispatch('user/resetToken')
        this.$message.error('登录已过期，请重新登录')
        this.$router.push('/login')
      }
    } catch (error) {
      console.error('检查token过期失败:', error)
    }
  }
}

new Vue({
  el: '#app',
  router,
  store,
  render: h => h(App),
  mounted() {
    initTokenManager()
  }
})
