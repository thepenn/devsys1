import request from '@/utils/request'

export function getTemplates() {
  return request({
    url: '/sys/config/templates',
    method: 'get'
  })
}

export function listConfig(query) {
  return request({
    url: '/sys/config',
    method: 'get',
    params: query
  })
}

export function getConfig(key) {
  return request({
    url: `/sys/config/${key}`,
    method: 'get'
  })
}

export function addConfig(data) {
  return request({
    url: '/sys/config',
    method: 'post',
    data
  })
}

export function updateConfig(key, data) {
  return request({
    url: `/sys/config/${key}`,
    method: 'put',
    data
  })
}

export function deleteConfig(key) {
  return request({
    url: `/sys/config/${key}`,
    method: 'delete'
  })
}
