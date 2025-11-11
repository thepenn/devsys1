<template> <div class="build-detail-container">
    <!-- 构建头部信息 -->
    <div class="build-header">
      <div class="build-info">
        <div class="build-title">
          <div class="build-title-text">
            <router-link
              v-if="buildPipelineId"
              :to="`/project/pipeline/${buildPipelineId}`"
              class="project-link"
            >
              {{ buildPipelineName || '流水线' }}
            </router-link>
            <span v-else class="project-link">
              {{ buildPipelineName || '流水线' }}
            </span>
            <span class="separator">/</span>
            <span class="build-number">#{{ build.build_number }}</span>
          </div>
        </div>
        <div class="build-meta">
          <el-tag :type="getBuildStatusType(build.status)" size="small">
            <i :class="getBuildStatusIcon(build.status)" />
            {{ getBuildStatusText(build.status) }}
          </el-tag>
          <span class="meta-item">
            <i class="el-icon-branch" />
            {{ build.branch }}
          </span>
          <span v-if="build.commit_id" class="meta-item commit-id">
            <i class="el-icon-document-copy" />
            {{ build.commit_id.substring(0, 8) }}
          </span>
          <span v-if="build.commit_author" class="meta-item">
            <i class="el-icon-user" />
            {{ build.commit_author }}
          </span>
          <span v-if="build.started_at" class="meta-item">
            <i class="el-icon-time" />
            {{ formatDuration(build.duration) }}
          </span>
        </div>
      </div>
      <div class="build-actions">
        <el-button 
          v-if="build.status === 'running'" 
          type="danger" 
          size="small"
          icon="el-icon-close"
          @click="handleCancel"
        >
          取消
        </el-button>
        <el-button 
          v-if="build.status === 'failed' || build.status === 'cancelled'" 
          type="primary" 
          size="small"
          icon="el-icon-refresh"
          @click="handleRetry"
        >
          重试
        </el-button>
        <el-button 
          size="small"
          icon="el-icon-back"
          @click="$router.back()"
        >
          返回
        </el-button>
      </div>
    </div>

    <!-- 流水线流向图 -->
    <div class="pipeline-flow-section">
      <div class="section-title">流水线流向</div>
      <div class="pipeline-flow">
          <div class="flow-container">
            <template v-for="(workflow, index) in build.workflows">
              <div 
                :key="workflow.id"
                class="flow-stage"
              >
                <div class="stage-header">
                  <i 
                    :class="getWorkflowStatusIcon(workflow.status)" 
                    :style="{ color: getWorkflowStatusColor(workflow.status) }"
                  />
                  <span class="stage-name">{{ workflow.name }}</span>
                  <span v-if="workflow.started && workflow.finished" class="stage-duration">
                    {{ formatDuration(workflow.finished - workflow.started) }}
                  </span>
                </div>
                <div class="stage-steps">
                  <div
                    v-for="step in workflow.steps"
                    :key="step.id"
                    class="flow-step"
                    :class="getStepClass(step)"
                    @click="handleStepClick(step)"
                  >
                    <div class="step-icon">
                      <i :class="getStepStatusIcon(step.status)" />
                    </div>
                    <div class="step-info">
                      <div class="step-name">{{ step.name }}</div>
                      <div class="step-status">{{ getStepStatusText(step.status) }}</div>
                    </div>
                    <!-- 审批按钮 -->
                    <div v-if="isApprovalStep(step) && step.status === 'waiting_approval'" class="step-approval-actions">
                      <el-button 
                        type="success" 
                        size="mini"
                        icon="el-icon-check"
                        circle
                        @click.stop="handleApprove(step)"
                      />
                      <el-button 
                        type="danger" 
                        size="mini"
                        icon="el-icon-close"
                        circle
                        @click.stop="handleReject(step)"
                      />
                    </div>
                  </div>
                </div>
              </div>
              <!-- 连接线（如果有下一个 stage） -->
              <div 
                v-if="index < build.workflows.length - 1" 
                :key="`connector-${workflow.id}`"
                class="stage-connector"
              >
                <i class="el-icon-right" />
              </div>
            </template>
          </div>
      </div>
    </div>

    <!-- 执行日志 -->
    <div class="logs-section">
      <div class="section-title">执行日志</div>
      <div class="build-content">
          <!-- 左侧：Workflow/Step 列表 -->
          <div class="workflow-list">
        <div 
          v-for="workflow in build.workflows" 
          :key="workflow.id"
          class="workflow-card"
        >
          <!-- Workflow 头部 -->
          <div 
            class="workflow-header"
            @click="toggleWorkflow(workflow.id)"
          >
            <div class="workflow-info">
              <i 
                class="el-icon-arrow-right collapse-icon"
                :class="{ 'is-expanded': !collapsedWorkflows[workflow.id] }"
              />
              <i 
                :class="getWorkflowStatusIcon(workflow.status)" 
                class="status-icon"
                :style="{ color: getWorkflowStatusColor(workflow.status) }"
              />
              <span class="workflow-name">{{ workflow.name }}</span>
            </div>
            <span v-if="workflow.started && workflow.finished" class="workflow-duration">
              {{ formatDuration(workflow.finished - workflow.started) }}
            </span>
          </div>

          <!-- Workflow Steps -->
          <div 
            v-show="!collapsedWorkflows[workflow.id]"
            class="workflow-steps"
          >
            <div
              v-for="step in workflow.steps"
              :key="step.id"
              class="step-item"
              :class="{ 'is-active': selectedStepId === step.id }"
              @click="selectStep(step)"
            >
              <i 
                :class="getStepStatusIcon(step.status)" 
                class="status-icon"
                :style="{ color: getStepStatusColor(step.status) }"
              />
              <span class="step-name">{{ step.name }}</span>
              <span v-if="step.started && step.finished" class="step-duration">
                {{ formatDuration(step.finished - step.started) }}
              </span>
            </div>
          </div>
        </div>

        <!-- 构建变量 -->
        <div v-if="allVariables && Object.keys(allVariables).length > 0" class="workflow-card">
          <div class="workflow-header" @click="showVariables = !showVariables">
            <div class="workflow-info">
              <i 
                class="el-icon-arrow-right collapse-icon"
                :class="{ 'is-expanded': showVariables }"
              />
              <i class="el-icon-tickets status-icon" style="color: #909399;" />
              <span class="workflow-name">构建变量</span>
            </div>
          </div>
          <div v-show="showVariables" class="workflow-steps">
            <div class="variables-list">
              <!-- Pipeline 全局变量 -->
              <div v-if="hasPipelineVariables" class="variable-section">
                <div class="variable-section-title">Pipeline 全局变量</div>
                <div v-for="(value, key) in pipelineVariables" :key="'pipeline-' + key" class="variable-item">
                  <code>{{ key }}={{ value }}</code>
                </div>
              </div>
              
              <!-- 构建运行时变量 -->
              <div v-if="hasBuildVariables" class="variable-section">
                <div class="variable-section-title">构建运行时变量</div>
                <div v-for="(value, key) in build.variables" :key="'build-' + key" class="variable-item">
                  <code>{{ key }}={{ value }}</code>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧：日志显示区域 -->
      <div class="log-container">
        <div v-if="!selectedStep" class="log-placeholder">
          <i class="el-icon-document" style="font-size: 48px; color: #DCDFE6;" />
          <p>请选择一个步骤查看日志</p>
        </div>
        <div v-else class="log-content">
          <!-- 日志头部 -->
          <div class="log-header">
            <div class="log-title">
              <i :class="getStepStatusIcon(selectedStep.status)" :style="{ color: getStepStatusColor(selectedStep.status) }" />
              <span>{{ selectedStep.name }}</span>
            </div>
            <div class="log-actions">
              <el-button 
                size="mini" 
                icon="el-icon-refresh"
                @click="loadStepLogs(selectedStep)"
              >
                刷新
              </el-button>
              <el-button 
                size="mini" 
                icon="el-icon-download"
                @click="downloadLogs"
              >
                下载
              </el-button>
            </div>
          </div>

          <!-- 审批界面 (如果是审批步骤) -->
          <div v-if="isApprovalStep(selectedStep)" class="approval-container">
            <div class="approval-info">
              <i 
                :class="selectedStep.status === 'success' ? 'el-icon-circle-check' : selectedStep.status === 'failure' ? 'el-icon-circle-close' : 'el-icon-warning'" 
                :style="{ fontSize: '48px', color: selectedStep.status === 'success' ? '#67C23A' : selectedStep.status === 'failure' ? '#F56C6C' : '#E6A23C' }"
              />
              <h3>{{ selectedStep.status === 'success' ? '审批已通过' : selectedStep.status === 'failure' ? '审批已拒绝' : selectedStep.status === 'waiting_approval' ? '等待审批' : '等待前置步骤完成' }}</h3>
              <p v-if="selectedStep.settings && selectedStep.settings.message && selectedStep.status === 'waiting_approval'">
                {{ selectedStep.settings.message }}
              </p>
              <p v-else-if="selectedStep.status === 'waiting_approval'">此步骤需要人工审批才能继续执行</p>
              <p v-else-if="selectedStep.status === 'pending'">等待前置步骤完成后才能进行审批</p>
              
              <div v-if="selectedStep.status === 'waiting_approval'" class="approval-actions">
                <el-button 
                  type="success" 
                  icon="el-icon-check"
                  size="large"
                  @click="handleApprove(selectedStep)"
                >
                  同意继续
                </el-button>
                <el-button 
                  type="danger" 
                  icon="el-icon-close"
                  size="large"
                  @click="handleReject(selectedStep)"
                >
                  拒绝
                </el-button>
              </div>
              
              <div v-else class="approval-result">
                <el-tag 
                  :type="selectedStep.status === 'success' ? 'success' : 'danger'"
                  size="large"
                >
                  {{ selectedStep.status === 'success' ? '已同意' : '已拒绝' }}
                </el-tag>
                <div v-if="selectedStep.approved_by" class="approval-info-text">
                  <p>审批人：{{ selectedStep.approved_by }}</p>
                  <p v-if="selectedStep.approved_at">
                    审批时间：{{ formatTimestamp(selectedStep.approved_at) }}
                  </p>
                  <p v-if="selectedStep.approval_comment" class="approval-comment">
                    审批意见：{{ selectedStep.approval_comment }}
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- 日志内容 (非审批步骤) -->
          <div v-else ref="logContent" class="log-body">
            <div v-if="loadingLogs" class="log-loading">
              <i class="el-icon-loading" />
              <span>加载日志中...</span>
            </div>
            <div v-else-if="logs.length === 0" class="log-empty">
              <i class="el-icon-document" />
              <span>暂无日志</span>
            </div>
            <div v-else class="log-lines">
              <div 
                v-for="(log, index) in logs" 
                :key="index" 
                class="log-line"
              >
                <span class="line-number">{{ log.line }}</span>
                <span class="line-content">{{ log.data }}</span>
              </div>
            </div>
          </div>
          </div>
        </div>
    </div>
  </div>
</template>

<script>
import { getBuild, cancelBuild, triggerBuild } from '@/api/project/pipeline'
import { approveStep, rejectStep } from '@/api/project/approval'

export default {
  name: 'BuildDetail',
  data() {
    return {
      build: {
        id: null,
        pipeline_id: null,
        pipeline_name: '',
        build_number: 0,
        status: 'pending',
        branch: '',
        commit_id: '',
        commit_author: '',
        started_at: 0,
        finished_at: 0,
        duration: 0,
        workflows: [],
        variables: {},
        pipeline: null // 添加 pipeline 信息
      },
      selectedStep: null,
      selectedStepId: null,
      logs: [],
      loadingLogs: false,
      collapsedWorkflows: {},
      showVariables: false,
      eventSource: null,
      buildEventSource: null
    }
  },
  computed: {
    // Pipeline 全局变量（从 YAML 的 variables 字段）
    pipelineVariables() {
      if (this.build.pipeline && this.build.pipeline.variables) {
        return this.build.pipeline.variables
      }
      return {}
    },

    hasPipelineVariables() {
      return Object.keys(this.pipelineVariables).length > 0
    },

    hasBuildVariables() {
      return this.build.variables && Object.keys(this.build.variables).length > 0
    },

    allVariables() {
      return {
        ...this.pipelineVariables,
        ...(this.build.variables || {})
      }
    },

    buildPipelineId() {
      if (this.build.pipeline_id) {
        return this.build.pipeline_id
      }
      if (this.build.pipeline && this.build.pipeline.id) {
        return this.build.pipeline.id
      }
      return null
    },

    buildPipelineName() {
      if (this.build.pipeline_name) {
        return this.build.pipeline_name
      }
      if (this.build.pipeline) {
        return this.build.pipeline.display_name || this.build.pipeline.name || ''
      }
      return ''
    }
  },
  created() {
    this.loadBuildDetail()
  },
  beforeDestroy() {
    this.closeSSE()
    this.closeBuildSSE()
  },
  methods: {
    async loadBuildDetail() {
      console.log('Route params:', this.$route.params)
      const buildId = this.$route.params.buildId
      console.log('Build ID from route:', buildId)
      if (!buildId) {
        this.$message.error('构建 ID 无效')
        return
      }

      try {
        const response = await getBuild(buildId)
        this.build = response
        this.build.pipeline_id = this.build.pipeline_id || (this.build.pipeline && this.build.pipeline.id) || null
        if (!this.build.pipeline_name && this.build.pipeline) {
          this.build.pipeline_name = this.build.pipeline.display_name || this.build.pipeline.name || ''
        }
        
        // 如果构建正在运行，使用 SSE 监听状态更新（不使用轮询）
        if (this.build.status === 'running' || 
            this.build.status === 'pending' || 
            this.build.status === 'waiting_approval') {
          this.connectBuildSSE(buildId)
        } else {
          this.closeBuildSSE()
        }

        // 自动选择第一个步骤
        if (!this.selectedStep && this.build.workflows && this.build.workflows.length > 0) {
          const firstWorkflow = this.build.workflows[0]
          if (firstWorkflow.steps && firstWorkflow.steps.length > 0) {
            this.selectStep(firstWorkflow.steps[0])
          }
        }
      } catch (error) {
        this.$message.error('加载构建详情失败')
        console.error(error)
      }
    },

    selectStep(step) {
      this.selectedStep = step
      this.selectedStepId = step.id
      this.loadStepLogs(step)
    },

    async loadStepLogs(step) {
      this.loadingLogs = true
      this.logs = []

      // 使用 SSE (Server-Sent Events) 流式加载日志（参考 Woodpecker）
      this.connectSSE(step.id)
    },

    connectSSE(stepId) {
      this.closeSSE()

      const url = `/api/v1/stream/logs/${stepId}`
      console.log('Connecting to SSE:', url)

      this.eventSource = new EventSource(url)

      this.eventSource.onopen = () => {
        console.log('SSE connected')
        this.loadingLogs = false
      }

      this.eventSource.addEventListener('log', (event) => {
        try {
          const logEntry = JSON.parse(event.data)
          this.logs.push({
            line: logEntry.line,
            data: logEntry.data,
            time: logEntry.time
          })
          this.$nextTick(() => {
            this.scrollToBottom()
          })
        } catch (error) {
          console.error('Failed to parse log:', error)
        }
      })

      this.eventSource.addEventListener('end', () => {
        console.log('Log stream ended')
        this.closeSSE()
      })

      this.eventSource.addEventListener('error', (event) => {
        console.error('SSE error:', event)
        if (event.data) {
          this.$message.error(`日志加载失败: ${event.data}`)
        }
        this.closeSSE()
        this.loadingLogs = false
      })

      this.eventSource.onerror = (error) => {
        console.error('SSE connection error:', error)
        this.closeSSE()
        this.loadingLogs = false
      }
    },

    closeSSE() {
      if (this.eventSource) {
        this.eventSource.close()
        this.eventSource = null
      }
    },

    connectBuildSSE(buildId) {
      this.closeBuildSSE()

      const url = `/api/v1/stream/builds/${buildId}`
      console.log('Connecting to Build SSE:', url)

      this.buildEventSource = new EventSource(url)

      this.buildEventSource.onopen = () => {
        console.log('Build SSE connected')
      }

      this.buildEventSource.addEventListener('build', (event) => {
        try {
          const data = JSON.parse(event.data)
          console.log('Build status update:', data)
          
          // 更新 build 和 workflows
          if (data.build) {
            this.build = { ...this.build, ...data.build }
            this.build.pipeline_id = this.build.pipeline_id || (this.build.pipeline && this.build.pipeline.id) || null
            if (!this.build.pipeline_name && this.build.pipeline) {
              this.build.pipeline_name = this.build.pipeline.display_name || this.build.pipeline.name || ''
            }
          }
          if (data.workflows) {
            this.build.workflows = data.workflows
          }

          // 如果当前选中的步骤状态变化，重新加载日志
          if (this.selectedStep) {
            const updatedStep = this.findStepById(this.selectedStep.id)
            if (updatedStep && updatedStep.status !== this.selectedStep.status) {
              this.selectedStep = updatedStep
              if (updatedStep.status === 'waiting_approval') {
                // 审批步骤激活，不需要重新加载日志
                this.closeSSE()
              }
            }
          }
        } catch (error) {
          console.error('Failed to parse build update:', error)
        }
      })

      this.buildEventSource.addEventListener('end', () => {
        console.log('Build stream ended')
        this.closeBuildSSE()
      })

      this.buildEventSource.addEventListener('error', (event) => {
        console.error('Build SSE error:', event)
        this.closeBuildSSE()
      })

      this.buildEventSource.onerror = (error) => {
        console.error('Build SSE connection error:', error)
        this.closeBuildSSE()
      }
    },

    closeBuildSSE() {
      if (this.buildEventSource) {
        this.buildEventSource.close()
        this.buildEventSource = null
      }
    },

    findStepById(stepId) {
      if (!this.build.workflows) return null
      for (const workflow of this.build.workflows) {
        if (workflow.steps) {
          const step = workflow.steps.find(s => s.id === stepId)
          if (step) return step
        }
      }
      return null
    },

    scrollToBottom() {
      if (this.$refs.logContent) {
        this.$refs.logContent.scrollTop = this.$refs.logContent.scrollHeight
      }
    },

    toggleWorkflow(workflowId) {
      this.$set(this.collapsedWorkflows, workflowId, !this.collapsedWorkflows[workflowId])
    },

    async handleCancel() {
      try {
        await this.$confirm('确定要取消此构建吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })

        await cancelBuild(this.build.id)
        this.$message.success('构建已取消')
        this.loadBuildDetail()
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('取消构建失败')
        }
      }
    },

    async handleRetry() {
      try {
        const params = {
          pipeline_id: this.build.pipeline_id || (this.build.pipeline && this.build.pipeline.id),
          branch: this.build.branch
        }
        if (!params.pipeline_id) {
          this.$message.error('缺少流水线信息，无法重试')
          return
        }
        if (this.build.commit_id) {
          params.commit_id = this.build.commit_id
        }

        const response = await triggerBuild(params)
        this.$message.success(`已触发新构建 #${response.build_number}`)
        this.$router.push(`/project/pipeline/${params.pipeline_id}/build/${response.id}`)
      } catch (error) {
        this.$message.error('触发构建失败')
      }
    },

    downloadLogs() {
      if (!this.logs || this.logs.length === 0) {
        this.$message.warning('暂无日志可下载')
        return
      }

      const content = this.logs.map(log => log.data).join('\n')
      const blob = new Blob([content], { type: 'text/plain' })
      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `build-${this.build.build_number}-${this.selectedStep.name}.log`
      a.click()
      window.URL.revokeObjectURL(url)
    },

    // 状态相关方法
    getBuildStatusType(status) {
      const typeMap = {
        pending: 'info',
        running: 'warning',
        success: 'success',
        failed: 'danger',
        error: 'danger',
        cancelled: 'info',
        killed: 'info'
      }
      return typeMap[status] || 'info'
    },

    getBuildStatusText(status) {
      const textMap = {
        pending: '等待中',
        running: '运行中',
        success: '成功',
        failed: '失败',
        error: '错误',
        cancelled: '已取消',
        killed: '已取消'
      }
      return textMap[status] || status
    },

    getBuildStatusIcon(status) {
      const iconMap = {
        pending: 'el-icon-time',
        running: 'el-icon-loading',
        success: 'el-icon-success',
        failed: 'el-icon-error',
        error: 'el-icon-error',
        cancelled: 'el-icon-remove-outline',
        killed: 'el-icon-remove-outline'
      }
      return iconMap[status] || 'el-icon-question'
    },

    getWorkflowStatusIcon(status) {
      return this.getBuildStatusIcon(status)
    },

    getWorkflowStatusColor(status) {
      const colorMap = {
        pending: '#909399',
        running: '#E6A23C',
        success: '#67C23A',
        failed: '#F56C6C',
        error: '#F56C6C',
        cancelled: '#909399',
        killed: '#909399'
      }
      return colorMap[status] || '#909399'
    },

    getStepStatusIcon(status) {
      return this.getBuildStatusIcon(status)
    },

    getStepStatusColor(status) {
      return this.getWorkflowStatusColor(status)
    },

    formatDuration(seconds) {
      if (!seconds || seconds === 0) return '-'
      
      const hours = Math.floor(seconds / 3600)
      const minutes = Math.floor((seconds % 3600) / 60)
      const secs = seconds % 60

      if (hours > 0) {
        return `${hours}h ${minutes}m ${secs}s`
      } else if (minutes > 0) {
        return `${minutes}m ${secs}s`
      } else {
        return `${secs}s`
      }
    },

    // 判断是否为审批步骤
    isApprovalStep(step) {
      if (!step || !step.settings) return false
      return step.settings.type === 'approval' || step.type === 'approval'
    },

    // 获取步骤状态文本
    getStepStatusText(status) {
      const textMap = {
        pending: '等待中',
        running: '运行中',
        success: '成功',
        failed: '失败',
        error: '错误',
        cancelled: '已取消',
        killed: '已取消',
        waiting_approval: '等待审批'
      }
      return textMap[status] || status
    },

    // 获取步骤样式类
    getStepClass(step) {
      return {
        'step-pending': step.status === 'pending',
        'step-running': step.status === 'running',
        'step-success': step.status === 'success',
        'step-failed': step.status === 'failed' || step.status === 'error',
        'step-waiting-approval': step.status === 'waiting_approval'
      }
    },

    // 点击步骤（流向图中）
    handleStepClick(step) {
      // 选中该步骤并滚动到日志区域
      this.selectStep(step)
      // 滚动到日志区域
      this.$nextTick(() => {
        const logsSection = document.querySelector('.logs-section')
        if (logsSection) {
          logsSection.scrollIntoView({ behavior: 'smooth', block: 'start' })
        }
      })
    },

    // 处理审批
    async handleApprove(step) {
      try {
        // 使用 MessageBox 的 prompt 模式获取审批意见
        const { value: comment } = await this.$prompt('请输入审批意见（可选）', '审批通过', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          inputType: 'textarea',
          inputPlaceholder: '请输入审批意见...',
          inputValidator: null // 不强制要求输入
        })

        // 调用审批 API
        await approveStep(this.build.id, step.id, comment || '')
        this.$message.success('审批已通过')
        
        // 刷新构建详情
        await this.loadBuildDetail()
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('审批失败：' + (error.message || error))
        }
      }
    },

    // 处理拒绝
    async handleReject(step) {
      try {
        // 使用 MessageBox 的 prompt 模式获取拒绝原因
        const { value: comment } = await this.$prompt('请输入拒绝原因', '拒绝审批', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          inputType: 'textarea',
          inputPlaceholder: '请输入拒绝原因...',
          inputValidator: (value) => {
            if (!value || value.trim() === '') {
              return '拒绝原因不能为空'
            }
            return true
          }
        })

        // 调用拒绝 API
        await rejectStep(this.build.id, step.id, comment)
        this.$message.warning('审批已拒绝')
        
        // 刷新构建详情
        await this.loadBuildDetail()
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('拒绝失败：' + (error.message || error))
        }
      }
    },

    formatTimestamp(timestamp) {
      if (!timestamp) return '-'
      const date = new Date(timestamp * 1000)
      return date.toLocaleString('zh-CN')
    }
  }
}
</script>

<style scoped lang="scss">
.build-detail-container {
  min-height: calc(100vh - 84px);
  display: flex;
  flex-direction: column;
  background-color: #f5f5f5;
}

.section-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  padding: 16px 24px 12px;
  background: white;
  border-bottom: 1px solid #e8e8e8;
}

.pipeline-flow-section {
  background: white;
  margin-bottom: 16px;
}

.logs-section {
  background: white;
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 500px;
}

.build-header {
  background: white;
  padding: 16px 24px;
  border-bottom: 1px solid #e8e8e8;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.build-info {
  flex: 1;
}

.build-title {
  font-size: 20px;
  font-weight: 500;
  margin-bottom: 8px;
  display: flex;
  align-items: center;

  .build-title-text {
    display: inline-flex;
    align-items: center;
  }
  
  .project-link {
    color: #409EFF;
    text-decoration: none;
    
    &:hover {
      text-decoration: underline;
    }
  }
  
  .separator {
    margin: 0 8px;
    color: #909399;
  }
  
  .build-number {
    color: #303133;
  }
}

.build-meta {
  display: flex;
  align-items: center;
  gap: 16px;
  font-size: 14px;
  
  .meta-item {
    color: #606266;
    
    i {
      margin-right: 4px;
    }
    
    &.commit-id {
      font-family: 'Courier New', monospace;
    }
  }
}

.build-content {
  flex: 1;
  display: flex;
  min-height: 0;
  gap: 16px;
  padding: 16px;
}

.workflow-list {
  width: 320px;
  flex-shrink: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.workflow-card {
  background: white;
  border-radius: 8px;
  border: 1px solid #e8e8e8;
  overflow: hidden;
}

.workflow-header {
  padding: 12px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor: pointer;
  user-select: none;
  
  &:hover {
    background-color: #f5f7fa;
  }
}

.workflow-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
  
  .collapse-icon {
    transition: transform 0.3s;
    color: #909399;
    
    &.is-expanded {
      transform: rotate(90deg);
    }
  }
  
  .status-icon {
    font-size: 16px;
  }
  
  .workflow-name {
    font-weight: 500;
    color: #303133;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}

.workflow-duration {
  font-size: 12px;
  color: #909399;
  margin-left: 8px;
}

.workflow-steps {
  border-top: 1px solid #f0f0f0;
}

.step-item {
  padding: 10px 16px 10px 40px;
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  transition: background-color 0.2s;
  
  &:hover {
    background-color: #f5f7fa;
  }
  
  &.is-active {
    background-color: #ecf5ff;
    border-left: 3px solid #409EFF;
  }
  
  .status-icon {
    font-size: 14px;
  }
  
  .step-name {
    flex: 1;
    color: #606266;
    font-size: 14px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .step-duration {
    font-size: 12px;
    color: #909399;
  }
}

.variables-list {
  padding: 12px 16px;
}

.variable-section {
  margin-bottom: 20px;

  &:last-child {
    margin-bottom: 0;
  }
}

.variable-section-title {
  font-size: 14px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 10px;
  padding-bottom: 6px;
  border-bottom: 2px solid #409EFF;
}

.variable-item {
  padding: 6px 0;
  
  code {
    font-family: 'Courier New', monospace;
    font-size: 13px;
    color: #303133;
    background-color: #f5f7fa;
    padding: 2px 6px;
    border-radius: 3px;
  }
}

.log-container {
  flex: 1;
  background: white;
  border-radius: 8px;
  border: 1px solid #e8e8e8;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.log-placeholder {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #909399;
  
  p {
    margin-top: 16px;
    font-size: 14px;
  }
}

.log-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.log-header {
  padding: 12px 16px;
  border-bottom: 1px solid #e8e8e8;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.log-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
  color: #303133;
  
  i {
    font-size: 16px;
  }
}

.log-body {
  height: 850px;
  max-height: 850px;
  overflow-y: auto;
  background-color: #1e1e1e;
  color: #d4d4d4;
  font-family: 'Courier New', Consolas, monospace;
  font-size: 13px;
  line-height: 1.6;
}

.log-loading,
.log-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #909399;
  gap: 12px;
  
  i {
    font-size: 32px;
  }
}

.log-lines {
  padding: 12px 0;
}

.log-line {
  display: flex;
  padding: 0 16px;
  
  &:hover {
    background-color: rgba(255, 255, 255, 0.05);
  }
  
  .line-number {
    flex-shrink: 0;
    width: 60px;
    color: #858585;
    text-align: right;
    padding-right: 16px;
    user-select: none;
  }
  
  .line-content {
    flex: 1;
    white-space: pre-wrap;
    word-break: break-all;
  }
}

/* 滚动条样式 */
.workflow-list::-webkit-scrollbar,
.log-body::-webkit-scrollbar {
  width: 8px;
  height: 8px;
}

.workflow-list::-webkit-scrollbar-thumb,
.log-body::-webkit-scrollbar-thumb {
  background-color: rgba(0, 0, 0, 0.2);
  border-radius: 4px;
  
  &:hover {
    background-color: rgba(0, 0, 0, 0.3);
  }
}

.log-body::-webkit-scrollbar-track {
  background-color: #1e1e1e;
}

.approval-container {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
}

.approval-info {
  text-align: center;
  max-width: 500px;
  
  h3 {
    margin: 20px 0 10px;
    font-size: 24px;
    color: #303133;
  }
  
  p {
    margin: 10px 0 30px;
    font-size: 14px;
    color: #606266;
    line-height: 1.6;
  }
}

.approval-actions {
  display: flex;
  gap: 20px;
  justify-content: center;
  margin-top: 30px;
  
  .el-button {
    min-width: 120px;
  }
}

.approval-result {
  margin-top: 30px;
  
  .el-tag {
    font-size: 16px;
    padding: 10px 20px;
  }
}

/* 选项卡样式 */
.build-tabs {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: white;
  margin: 0 16px 16px;
  border-radius: 8px;
  overflow: hidden;
}

.build-tabs ::v-deep .el-tabs__content {
  flex: 1;
  overflow: hidden;
}

.build-tabs ::v-deep .el-tab-pane {
  height: 100%;
  overflow: auto;
}

/* 流水线流向图样式 */
.pipeline-flow {
  padding: 24px;
  min-height: 500px;
}

.flow-container {
  display: flex;
  align-items: flex-start;
  gap: 24px;
  overflow-x: auto;
  padding-bottom: 20px;
}

.flow-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 250px;
}

.stage-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 20px;
  background: #f5f7fa;
  border-radius: 8px;
  margin-bottom: 16px;
  font-weight: 500;
  white-space: nowrap;
  
  i {
    font-size: 18px;
  }
  
  .stage-name {
    font-size: 16px;
    color: #303133;
  }
  
  .stage-duration {
    font-size: 12px;
    color: #909399;
    margin-left: 8px;
  }
}

.stage-steps {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
}

.flow-step {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  background: white;
  border: 2px solid #e8e8e8;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
  
  &:hover {
    border-color: #409EFF;
    box-shadow: 0 2px 12px rgba(64, 158, 255, 0.15);
    transform: translateY(-2px);
  }
  
  &.step-pending {
    border-color: #909399;
    
    .step-icon {
      background: #f4f4f5;
      color: #909399;
    }
  }
  
  &.step-running {
    border-color: #E6A23C;
    
    .step-icon {
      background: #fdf6ec;
      color: #E6A23C;
      
      i {
        animation: spin 1s linear infinite;
      }
    }
  }
  
  &.step-success {
    border-color: #67C23A;
    
    .step-icon {
      background: #f0f9ff;
      color: #67C23A;
    }
  }
  
  &.step-failed {
    border-color: #F56C6C;
    
    .step-icon {
      background: #fef0f0;
      color: #F56C6C;
    }
  }
  
  &.step-waiting-approval {
    border-color: #E6A23C;
    border-style: dashed;
    
    .step-icon {
      background: #fdf6ec;
      color: #E6A23C;
    }
  }
}

.step-info {
  flex: 1;
  min-width: 0;
  
  .step-name {
    font-size: 12px;
    font-weight: 500;
    color: #303133;
    margin-bottom: 2px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .step-status {
    font-size: 11px;
    color: #909399;
  }
}

.step-approval-actions {
  display: flex;
  gap: 4px;
  flex-shrink: 0;
}

.pipeline-flow {
  padding: 24px;
  overflow-x: auto;
  min-height: auto; // 自适应高度
}

.flow-container {
  display: flex;
  align-items: flex-start; // 顶部对齐，让高度自适应
  gap: 0;
  min-width: min-content;
  width: fit-content; // 宽度自适应内容
}

.flow-stage {
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.stage-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  
  i {
    font-size: 16px;
  }
  
  .stage-duration {
    font-size: 12px;
    color: #909399;
    font-weight: normal;
  }
}

.stage-steps {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 200px;
  position: relative;
}

.flow-step {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  background: white;
  border: 2px solid #E4E7ED;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.3s;
  
  &:hover {
    border-color: #409EFF;
    box-shadow: 0 2px 8px rgba(64, 158, 255, 0.1);
  }
  
  &.step-pending {
    border-color: #E4E7ED;
    
    .step-icon {
      background: #f5f7fa;
      color: #909399;
    }
  }
  
  &.step-running {
    border-color: #409EFF;
    
    .step-icon {
      background: #ecf5ff;
      color: #409EFF;
    }
  }
  
  &.step-success {
    border-color: #67C23A;
    
    .step-icon {
      background: #f0f9ff;
      color: #67C23A;
    }
  }
  
  &.step-failed {
    border-color: #F56C6C;
    
    .step-icon {
      background: #fef0f0;
      color: #F56C6C;
    }
  }
  
  &.step-waiting-approval {
    border-color: #E6A23C;
    border-style: dashed;
    
    .step-icon {
      background: #fdf6ec;
      color: #E6A23C;
    }
  }
}

.step-icon {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  
  i {
    font-size: 16px;
  }
}

.stage-connector {
  display: flex;
  align-items: flex-start;
  justify-content: center;
  color: #DCDFE6;
  font-size: 20px;
  padding: 0 16px;
  padding-top: 60px; // stage-header (28px) + 半个步骤高度 (约32px)
}

.approval-info-text {
  margin-top: 16px;
  text-align: left;
  color: #606266;
  font-size: 14px;
  
  p {
    margin: 8px 0;
    line-height: 1.6;
  }
  
  .approval-comment {
    color: #909399;
    font-style: italic;
  }
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>
