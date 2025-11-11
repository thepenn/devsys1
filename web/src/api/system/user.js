import request from '@/utils/request'

export function login(data) {
  return request({
    url: '/login',
    method: 'post',
    data,
    baseURL: ''
  })
}

export function logout() {
  return request({
    url: '/logout',
    method: 'post',
    baseURL: ''
  })
}

export function refreshToken(data) {
  return request({
    url: '/sys/user/refresh',
    method: 'post',
    data
  })
}

export function getInfo() {
  return request({
    url: '/sys/user/profile',
    method: 'get'
  })
}

export function addUser(data) {
  return request({
    url: '/sys/users',
    method: 'post',
    data
  })
}

export function deleteUser(ids) {
  return request({
    url: '/sys/users/' + ids,
    method: 'delete'
  })
}

export function updateUser(id, data) {
  return request({
    url: `/sys/users/${id}`,
    method: 'put',
    data
  })
}

export function listUser(query) {
  return request({
    url: '/sys/users',
    method: 'get',
    params: query
  })
}

export function detailUser(id) {
  return request({
    url: `/sys/users/${id}`,
    method: 'get'
  })
}


// 修改个人信息
export function changeProfile(data) {
  return request({
    url: '/sys/user/profile',
    method: 'put',
    data: data
  })
}

// 修改密码
export function changePassword(data) {
  return request({
    url: '/sys/user/change-password',
    method: 'post',
    data: data
  })
}

// 重置密码
export function resetPassword(data) {
  return request({
    url: '/sys/user/reset-password',
    method: 'post',
    data: data
  })
}
