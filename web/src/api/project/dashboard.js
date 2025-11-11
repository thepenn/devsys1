import request from '@/utils/request'

// 获取仪表盘统计数据
export function getDashboardStats() {
  return request({
    url: '/dashboard/stats',
    method: 'get'
  })
}

// 获取部署趋势数据
export function getDeploymentTrend(params) {
  return request({
    url: '/dashboard/deployment-trend',
    method: 'get',
    params
  })
}

// 获取活跃项目
export function getActiveProjects(params) {
  return request({
    url: '/dashboard/active-projects',
    method: 'get',
    params
  })
}

// 获取最近部署
export function getRecentDeployments(params) {
  return request({
    url: '/dashboard/recent-deployments',
    method: 'get',
    params
  })
}

