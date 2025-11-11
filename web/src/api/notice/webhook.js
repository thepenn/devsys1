import request from '@/utils/request'

export function getWebhooks(params) {
  return request({
    url: '/notice/webhooks',
    method: 'get',
    params
  })
}

export function getWebhook(id) {
  return request({
    url: `/notice/webhooks/${id}`,
    method: 'get'
  })
}

export function createWebhook(data) {
  return request({
    url: '/notice/webhooks',
    method: 'post',
    data
  })
}

export function updateWebhook(id, data) {
  return request({
    url: `/notice/webhooks/${id}`,
    method: 'put',
    data
  })
}

export function deleteWebhook(id) {
  return request({
    url: `/notice/webhooks/${id}`,
    method: 'delete'
  })
}
