import { login, logout } from '@/api/system/user'
import { getToken, setToken, removeToken, getRefreshToken, setRefreshToken, removeRefreshToken } from '@/utils/auth'

// 从localStorage获取用户信息
const getUserInfo = () => {
  try {
    const userInfo = localStorage.getItem('user_info')
    return userInfo ? JSON.parse(userInfo) : null
  } catch (error) {
    console.error('获取用户信息失败:', error)
    return null
  }
}

// 从localStorage获取权限信息
const getPermissions = () => {
  try {
    const permissions = localStorage.getItem('user_permissions')
    return permissions ? JSON.parse(permissions) : []
  } catch (error) {
    console.error('获取权限信息失败:', error)
    return []
  }
}

const state = {
  token: getToken(),
  refreshToken: getRefreshToken(),
  name: '',
  roles: [],
  phone: '',
  email: '',
  description: '',
  nickname: '',
  permissions: getPermissions(),
  user: getUserInfo()
}

const mutations = {
  SET_TOKEN: (state, token) => {
    state.token = token
  },
  SET_NAME: (state, name) => {
    state.name = name
  },
  SET_ROLES: (state, roles) => {
    state.roles = roles
  },
  SET_PHONE: (state, phone) => {
    state.phone = phone
  },
  SET_EMAIL: (state, email) => {
    state.email = email
  },
  SET_NICKNAME: (state, nickname) => {
    state.nickname = nickname
  },
  SET_DEECRIPTION: (state, description) => {
    state.description = description
  },
  SET_PERMISSIONS: (state, permissions) => {
    state.permissions = permissions
    // 保存到localStorage
    try {
      localStorage.setItem('user_permissions', JSON.stringify(permissions))
    } catch (error) {
      console.error('保存权限信息失败:', error)
    }
  },
  SET_REFRESH_TOKEN: (state, refreshToken) => {
    state.refreshToken = refreshToken
  },
  SET_USER: (state, user) => {
    state.user = user
    // 保存到localStorage
    try {
      localStorage.setItem('user_info', JSON.stringify(user))
    } catch (error) {
      console.error('保存用户信息失败:', error)
    }
  }
}

const actions = {
  // user login
  login({ commit }, userInfo) {
    const { username, password, auth_type } = userInfo
    return new Promise((resolve, reject) => {
      login({ 
        username: username.trim(), 
        password: password,
        auth_type: auth_type || 'local'
      }).then(data => {
        if (!data) {
          reject('Verification failed, please Login again.')
        }
        
        // 保存token信息
        commit('SET_TOKEN', data.access_token)
        commit('SET_REFRESH_TOKEN', data.refresh_token)
        setToken(data.access_token)
        setRefreshToken(data.refresh_token) // 保存refresh token到Cookie
        
        // 保存用户信息
        if (data.user) {
          commit('SET_USER', data.user)
          commit('SET_NAME', data.user.nickname || data.user.username)
          commit('SET_PHONE', data.user.phone || '')
          commit('SET_EMAIL', data.user.email || '')
          commit('SET_NICKNAME', data.user.nickname || '')
          commit('SET_DEECRIPTION', data.user.description || '')
          commit('SET_ROLES', data.user.roles || [])
          
          // 处理权限逻辑
          let permissions = []
          if (data.user.username === 'admin') {
            // admin用户获得所有权限
            permissions = ['*']
          } else {
            // 其他用户从roles中获取权限
            if (data.user.roles && Array.isArray(data.user.roles)) {
              permissions = data.user.roles.map(role => {
                if (role.Permissions && Array.isArray(role.Permissions)) {
                  return role.Permissions.map(perm => perm.identity)
                }
                return []
              }).flat()
            }
          }
          commit('SET_PERMISSIONS', permissions)
        }
        
        resolve(data)
      }).catch(error => {
        reject(error)
      })
    })
  },

  // get user info
  getInfo({ commit, state }) {
    return new Promise((resolve, reject) => {
      // 直接从store中获取用户信息和权限
      if (state.user && state.permissions && state.permissions.length > 0) {
        resolve({ user: state.user, permissions: state.permissions })
        return
      }
      
      // 如果没有用户信息，说明未登录
      reject('用户未登录，请重新登录')
    })
  },

  // user logout
  logout({ commit, state, dispatch }) {
    return new Promise((resolve, reject) => {
      logout().then(() => {
        commit('SET_TOKEN', '')
        commit('SET_REFRESH_TOKEN', '')
        commit('SET_ROLES', [])
        commit('SET_PERMISSIONS', [])
        commit('SET_USER', null)
        commit('SET_NAME', '')
        commit('SET_PHONE', '')
        commit('SET_EMAIL', '')
        commit('SET_NICKNAME', '')
        commit('SET_DEECRIPTION', '')
        removeToken()
        removeRefreshToken() // 同时删除refresh token
        // 清除localStorage中的用户信息
        try {
          localStorage.removeItem('user_info')
          localStorage.removeItem('user_permissions')
        } catch (error) {
          console.error('清除用户信息失败:', error)
        }
        resolve()
      }).catch(error => {
        reject(error)
      })
    })
  },

  // remove token
  resetToken({ commit }) {
    return new Promise(resolve => {
      commit('SET_TOKEN', '')
      commit('SET_REFRESH_TOKEN', '')
      commit('SET_ROLES', [])
      commit('SET_PERMISSIONS', [])
      commit('SET_USER', null)
      commit('SET_NAME', '')
      commit('SET_PHONE', '')
      commit('SET_EMAIL', '')
      commit('SET_NICKNAME', '')
      commit('SET_DEECRIPTION', '')
      removeToken()
      removeRefreshToken() // 同时删除refresh token
      // 清除localStorage中的用户信息
      try {
        localStorage.removeItem('user_info')
        localStorage.removeItem('user_permissions')
      } catch (error) {
        console.error('清除用户信息失败:', error)
      }
      resolve()
    })
  }
}

export default {
  namespaced: true,
  state,
  mutations,
  actions
}
