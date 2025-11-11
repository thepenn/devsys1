import { getToken, setToken, removeToken, getRefreshToken, setRefreshToken, removeRefreshToken } from '@/utils/auth'
import { refreshToken as apiRefreshToken } from '@/api/system/user'
import { MessageBox } from 'element-ui'
import router from '@/router'

class TokenManager {
  constructor() {
    this.refreshTimer = null
    this.lastActivity = Date.now()
    this.isRefreshing = false
    this.isUserActive = false

    // 初始化活动监听
    this.initActivityListeners()

    // 初始化token检查
    this.initTokenCheck()
  }

  /**
   * 初始化用户活动监听器
   */
  initActivityListeners() {
    // 监听用户交互事件
    const events = [
      'mousedown', 'mousemove', 'mouseup',
      'keydown', 'keyup',
      'click', 'scroll',
      'input', 'change', 'focus',
      'touchstart', 'touchmove', 'touchend'
    ]

    const updateLastActivity = (event) => {
      // 只处理用户真实触发的事件
      if (event.isTrusted) {
        this.lastActivity = Date.now()
        this.isUserActive = true
      }
    }

    events.forEach(event => {
      document.addEventListener(event, updateLastActivity, { passive: true })
    })

    // 监听页面可见性变化
    document.addEventListener('visibilitychange', () => {
      if (document.hidden) {
        this.isUserActive = false
      } else {
        this.isUserActive = true
        this.lastActivity = Date.now()
      }
    })

    // 监听窗口失焦/获焦
    window.addEventListener('blur', () => {
      this.isUserActive = false
    })

    window.addEventListener('focus', () => {
      this.isUserActive = true
      this.lastActivity = Date.now()
    })

    // 每30秒检查一次用户是否活跃
    setInterval(() => {
      const timeSinceLastActivity = Date.now() - this.lastActivity
      if (timeSinceLastActivity > 2 * 60 * 1000) { // 2分钟无活动
        if (this.isUserActive) {
          this.isUserActive = false
        }
      }
    }, 30 * 1000)
  }

  /**
   * 初始化token检查机制
   */
  initTokenCheck() {
    // 每10秒检查一次token状态（更频繁的检查）
    setInterval(() => {
      this.checkTokenExpiration()
    }, 10 * 1000)

    // 立即检查一次
    this.checkTokenExpiration()
  }

  /**
   * 解析JWT token获取过期时间
   */
  parseJWT(token) {
    try {
      const base64Url = token.split('.')[1]
      const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/')
      const jsonPayload = decodeURIComponent(
        atob(base64)
          .split('')
          .map(c => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
          .join('')
      )
      return JSON.parse(jsonPayload)
    } catch (error) {
      return null
    }
  }

  /**
   * 检查token是否即将过期
   */
  checkTokenExpiration() {
    const token = getToken()
    if (!token) {
      return
    }

    const payload = this.parseJWT(token)
    if (!payload || !payload.exp) {
      return
    }

    const now = Math.floor(Date.now() / 1000)
    const exp = payload.exp
    const timeToExpire = exp - now

    // 如果token已经过期，提示用户重新登录
    if (timeToExpire <= 0) {
      this.handleTokenExpired()
      return
    }

    // 如果token在1分钟内过期，且用户活跃，提前刷新
    const isPageVisible = !document.hidden
    const hasRecentActivity = Date.now() - this.lastActivity < 30 * 1000
    const willExpireSoon = timeToExpire < 60 // 1分钟内过期

    // 关键：在token还有1分钟过期时，如果用户正在使用，就主动刷新
    if (willExpireSoon &&
        this.isUserActive &&
        isPageVisible &&
        hasRecentActivity) {
      this.autoRefreshToken()
    }
  }

  /**
   * 自动刷新token
   */
  async autoRefreshToken() {
    if (this.isRefreshing) {
      return
    }

    this.isRefreshing = true

    try {
      const refreshToken = getRefreshToken()
      
      if (!refreshToken) {
        throw new Error('refresh token不存在')
      }

      // 调用刷新token API
      const response = await apiRefreshToken({
        refresh_token: refreshToken
      })

      if (response && response.access_token) {
        // 更新access token
        setToken(response.access_token)

        // 更新refresh token（如果后端返回了新的）
        if (response.refresh_token) {
          setRefreshToken(response.refresh_token)
        }

        // 显示成功提示（可选）
        this.showRefreshSuccessNotification()
      } else {
        throw new Error('刷新token响应格式错误')
      }
    } catch (error) {
      this.handleRefreshError(error)
    } finally {
      this.isRefreshing = false
    }
  }

  /**
   * 处理token过期
   */
  handleTokenExpired() {
    // 清除token
    removeToken()
    removeRefreshToken()

    // 显示提示并跳转到登录页
    MessageBox.alert('会话超时，请重新登录', '提示', {
      confirmButtonText: '确定',
      type: 'warning',
      callback: () => {
        router.push('/login')
      }
    })
  }

  /**
   * 处理刷新token错误
   */
  handleRefreshError(error) {
    // 如果是认证错误，直接跳转登录
    if (error.response && (error.response.status === 401 || error.response.status === 403)) {
      this.handleTokenExpired()
      return
    }

    // 其他错误，静默处理
  }

  /**
   * 显示刷新成功通知（可选）
   */
  showRefreshSuccessNotification() {
    // 无感刷新，不显示任何提示
  }

  /**
   * 手动刷新token
   */
  async manualRefreshToken() {
    return this.autoRefreshToken()
  }

  /**
   * 销毁token管理器
   */
  destroy() {
    if (this.refreshTimer) {
      clearInterval(this.refreshTimer)
      this.refreshTimer = null
    }
  }
}

// 创建单例实例
let tokenManager = null

export function initTokenManager() {
  if (!tokenManager) {
    tokenManager = new TokenManager()
  }
  return tokenManager
}

export function getTokenManager() {
  return tokenManager
}

export default TokenManager
