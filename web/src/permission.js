import router from './router'
import store from './store'
import { Message } from 'element-ui'
import NProgress from 'nprogress' // progress bar
import 'nprogress/nprogress.css' // progress bar style
import { getToken } from '@/utils/auth' // get token from cookie
import getPageTitle from '@/utils/get-page-title'

NProgress.configure({ showSpinner: false }) // NProgress Configuration

const whiteList = ['/login', '/auth-redirect'] // no redirect whitelist

router.beforeEach(async(to, from, next) => {
  // start progress bar
  NProgress.start()

  // set page title
  document.title = getPageTitle(to.meta.title)

  // determine whether the user has logged in
  const hasToken = getToken()

  if (hasToken) {
    if (to.path === '/login') {
      // if is logged in, redirect to the home page
      next({ path: '/' })
      NProgress.done()
    } else {
      // determine whether the user has obtained his permission roles through getInfo
      const hasRoles = store.getters.roles && store.getters.roles.length > 0
      const hasPermissions = store.getters.permissions && store.getters.permissions.length > 0
      if (hasRoles || hasPermissions) {
        // 即使有权限，也需要确保路由已生成
        if (store.getters.permission_routes && store.getters.permission_routes.length > 0) {
          next()
        } else {
          try {
            const { permissions } = await store.dispatch('user/getInfo')
            const accessRoutes = await store.dispatch('permission/generateRoutes', permissions)
            router.addRoutes(accessRoutes)
            next({ ...to, replace: true })
          } catch (error) {
            console.error('重新生成路由失败:', error)
            await store.dispatch('user/resetToken')
            
            // 检查是否是token过期错误
            if (error && (error.message && error.message.includes('token') || error.response && error.response.status === 401)) {
              Message.error('登录已过期，请重新登录')
            } else {
              Message.error('重新生成路由失败')
            }
            
            next(`/login?redirect=${to.path}`)
            NProgress.done()
          }
        }
      } else {
        try {
          const { permissions } = await store.dispatch('user/getInfo')
          const accessRoutes = await store.dispatch('permission/generateRoutes', permissions)

          // dynamically add accessible routes
          router.addRoutes(accessRoutes)

          // hack method to ensure that addRoutes is complete
          // set the replace: true, so the navigation will not leave a history record
          next({ ...to, replace: true })
        } catch (error) {
          console.error('获取用户信息失败:', error)
          // remove token and go to login page to re-login
          await store.dispatch('user/resetToken')
          
          // 检查是否是token过期错误
          if (error && (error.message && error.message.includes('token') || error.response && error.response.status === 401)) {
            Message.error('登录已过期，请重新登录')
          } else {
            Message.error(error || '获取用户信息失败')
          }
          
          next(`/login?redirect=${to.path}`)
          NProgress.done()
        }
      }
    }
  } else {
    /* has no token*/
    if (whiteList.indexOf(to.path) !== -1) {
      // in the free login whitelist, go directly
      next()
    } else {
      // other pages that do not have permission to access are redirected to the login page.
      next(`/login?redirect=${to.path}`)
      NProgress.done()
    }
  }
})

router.afterEach(() => {
  // finish progress bar
  NProgress.done()
})
