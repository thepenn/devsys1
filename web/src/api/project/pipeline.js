import request from '@/utils/request'

// 获取 Pipeline 列表
export function getPipelines(params) {
  return request({
    url: '/pro/pipelines',
    method: 'get',
    params
  })
}

// 获取 Pipeline 详情
export function getPipeline(id) {
  return request({
    url: `/pro/pipelines/${id}`,
    method: 'get'
  })
}

// 创建 Pipeline（新建流水线基础信息）
export function createPipeline(data) {
  return request({
    url: '/pro/pipelines',
    method: 'post',
    data
  })
}

// 更新 Pipeline
export function updatePipeline(id, data) {
  return request({
    url: `/pro/pipelines/${id}`,
    method: 'put',
    data
  })
}

// 删除 Pipeline
export function deletePipeline(id) {
  return request({
    url: `/pro/pipelines/${id}`,
    method: 'delete'
  })
}

// 触发构建
export function triggerBuild(data) {
  return request({
    url: '/pro/pipelines/trigger',
    method: 'post',
    data
  })
}

// 获取构建列表
export function getBuilds(params) {
  return request({
    url: '/pro/pipelines/builds',
    method: 'get',
    params
  })
}

// 获取构建详情
export function getBuild(id) {
  return request({
    url: `/pro/pipelines/builds/${id}`,
    method: 'get'
  })
}

// 取消构建
export function cancelBuild(id) {
  return request({
    url: `/pro/pipelines/builds/${id}/cancel`,
    method: 'post'
  })
}

// 获取步骤日志
export function getStepLogs(uuid) {
  return request({
    url: `/pro/pipelines/steps/${uuid}/logs`,
    method: 'get'
  })
}
