import request from '@/utils/request'

// 获取所有凭证列表
export function getCredentialList(params) {
  return request({
    url: '/pro/credentials',
    method: 'get',
    params: {
      page: params.page || 1,
      per_page: params.page_size || 20,
      keyword: params.keyword || ''
    }
  })
}

// 获取项目凭证
export function getCredential(projectId) {
  return request({
    url: `/pro/projects/${projectId}/credential`,
    method: 'get'
  })
}

// 创建凭证
export function createCredential(data) {
  return request({
    url: '/pro/credentials',
    method: 'post',
    data
  })
}

// 更新凭证
export function updateCredential(id, data) {
  return request({
    url: `/pro/credentials/${id}`,
    method: 'put',
    data
  })
}

// 删除凭证
export function deleteCredential(id) {
  return request({
    url: `/pro/credentials/${id}`,
    method: 'delete'
  })
}

