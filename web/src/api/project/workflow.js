import request from '@/utils/request'

// 获取工作流列表
export function getWorkflows(params) {
  return request({
    url: '/pro/workflows',
    method: 'get',
    params
  })
}

// 获取工作流详情
export function getWorkflow(id) {
  return request({
    url: `/pro/workflows/${id}`,
    method: 'get'
  })
}

// 获取步骤列表
export function getSteps(params) {
  return request({
    url: '/pro/steps',
    method: 'get',
    params
  })
}

// 获取步骤详情
export function getStep(id) {
  return request({
    url: `/pro/steps/${id}`,
    method: 'get'
  })
}

// 获取步骤日志
export function getStepLogs(id) {
  return request({
    url: `/pro/steps/${id}/logs`,
    method: 'get'
  })
}

// 重试步骤
export function retryStep(id) {
  return request({
    url: `/pro/steps/${id}/retry`,
    method: 'post'
  })
}

