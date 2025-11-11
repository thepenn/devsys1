import request from '@/utils/request'

/**
 * 同意审批步骤
 * @param {number} buildId - 构建ID
 * @param {number} stepId - 步骤ID
 * @param {string} comment - 审批意见（可选）
 */
export function approveStep(buildId, stepId, comment = '') {
  return request({
    url: `/pro/builds/${buildId}/steps/${stepId}/approve`,
    method: 'post',
    data: {
      comment
    }
  })
}

/**
 * 拒绝审批步骤
 * @param {number} buildId - 构建ID
 * @param {number} stepId - 步骤ID
 * @param {string} comment - 拒绝原因（可选）
 */
export function rejectStep(buildId, stepId, comment = '') {
  return request({
    url: `/pro/builds/${buildId}/steps/${stepId}/reject`,
    method: 'post',
    data: {
      comment
    }
  })
}

