<template>
  <div class="app-container">
    <!-- 流水线头部 -->
    <el-card class="pipeline-header" shadow="never">
      <div class="header-content">
        <div class="pipeline-info">
          <div class="pipeline-title">
            <div>
              <h2>{{ pipeline.display_name || pipeline.name }}</h2>
              <p style="color: #909399; margin: 5px 0;">{{ pipeline.description || '暂无描述' }}</p>
              <el-tag v-if="pipeline.repository" size="small" type="info">
                仓库: {{ pipeline.repository }}
              </el-tag>
              <el-tag 
                :type="pipeline.enabled ? 'success' : 'danger'" 
                size="small" 
                style="margin-left: 8px;"
              >
                {{ pipeline.enabled ? '已启用' : '已禁用' }}
              </el-tag>
            </div>
          </div>
        </div>
        <div class="pipeline-actions">
          <el-button 
            v-if="hasPermission('pro_pipelines_list')"
            type="primary" 
            icon="el-icon-video-play" 
            @click="handleTriggerBuild"
          >
            触发构建
          </el-button>
          <el-button 
            v-if="hasPermission('pro_pipelines_update')"
            icon="el-icon-edit" 
            @click="handleEdit"
          >
            编辑配置
          </el-button>
          <el-button 
            icon="el-icon-back"
            @click="handleBack"
          >
            返回列表
          </el-button>
        </div>
      </div>
      
      <!-- 流水线统计 -->
      <el-row :gutter="20" style="margin-top: 20px;">
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">总执行次数</div>
            <div class="stat-value">{{ pipeline.total_executions || 0 }}</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">成功次数</div>
            <div class="stat-value" style="color: #67C23A;">
              {{ pipeline.success_count || 0 }}
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">失败次数</div>
            <div class="stat-value" style="color: #F56C6C;">
              {{ pipeline.failure_count || 0 }}
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">最后执行</div>
            <div class="stat-value">
              {{ pipeline.last_executed_at ? formatTimestamp(pipeline.last_executed_at) : '从未' }}
            </div>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- Tabs -->
    <el-tabs v-model="activeTab" style="margin-top: 20px;">
      <!-- 构建历史 -->
      <el-tab-pane label="构建历史" name="builds">
        <el-table 
          v-loading="buildLoading" 
          :data="buildList" 
          style="width: 100%;"
          stripe
        >
          <el-table-column label="构建号" width="100" align="center">
            <template v-slot="scope">
              <span style="font-weight: bold; color: #409EFF; cursor: pointer;" @click="handleBuildDetail(scope.row)">
                #{{ scope.row.build_number }}
              </span>
            </template>
          </el-table-column>

          <el-table-column label="状态" width="100" align="center">
            <template v-slot="scope">
              <el-tag :type="getBuildStatusType(scope.row.status)" size="small">
                {{ getBuildStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column label="分支" prop="branch" width="120" align="center">
            <template v-slot="scope">
              <i class="el-icon-branch" /> {{ scope.row.branch || '-' }}
            </template>
          </el-table-column>

          <el-table-column label="触发方式" width="100" align="center">
            <template v-slot="scope">
              <el-tag :type="scope.row.trigger === 'manual' ? 'warning' : 'info'" size="small">
                {{ scope.row.trigger === 'manual' ? '手动' : '自动' }}
              </el-tag>
            </template>
          </el-table-column>

          <el-table-column label="触发人" prop="trigger_by" width="100" align="center" />

          <el-table-column label="持续时间" width="100" align="center">
            <template v-slot="scope">
              {{ formatDuration(scope.row.duration) }}
            </template>
          </el-table-column>

          <el-table-column label="开始时间" width="160" align="center">
            <template v-slot="scope">
              {{ scope.row.started_at ? formatTimestamp(scope.row.started_at) : '-' }}
            </template>
          </el-table-column>

          <el-table-column label="操作" width="150" align="center" fixed="right">
            <template v-slot="scope">
              <el-button type="text" size="small" @click="handleBuildDetail(scope.row)">
                查看详情
              </el-button>
              <el-button 
                v-if="scope.row.status === 'running' && hasPermission('pro_pipelines_update')" 
                type="text" 
                size="small" 
                style="color: #F56C6C;"
                @click="handleCancelBuild(scope.row)"
              >
                取消
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="pagination-container">
          <el-pagination
            :current-page="buildQueryParams.page"
            :page-sizes="[10, 20, 50]"
            :page-size="buildQueryParams.per_page"
            :total="buildTotal"
            layout="total, sizes, prev, pager, next"
            @size-change="handleBuildSizeChange"
            @current-change="handleBuildCurrentChange"
          />
        </div>
      </el-tab-pane>

      <!-- Pipeline 配置 -->
      <el-tab-pane label="Pipeline 配置" name="pipeline">
        <el-card v-if="pipeline.id" shadow="never">
          <div slot="header">
            <span>流水线配置</span>
            <el-button 
              v-if="hasPermission('pro_pipelines_update')"
              style="float: right; padding: 3px 0" 
              type="text" 
              icon="el-icon-edit" 
              @click="handleEdit"
            >
              编辑配置
            </el-button>
          </div>

          <!-- Pipeline Stages -->
          <div v-if="pipeline.stages && pipeline.stages.length > 0" class="pipeline-section">
            <h4><i class="el-icon-connection" /> 流水线阶段</h4>
            <el-timeline>
              <el-timeline-item 
                v-for="(stage, index) in pipeline.stages" 
                :key="index"
                :icon="stage.enabled ? 'el-icon-check' : 'el-icon-close'"
                :type="stage.enabled ? 'primary' : 'info'"
              >
                <div class="stage-item">
                  <div class="stage-header">
                    <span class="stage-name">{{ stage.name }}</span>
                    <el-tag :type="stage.enabled ? 'success' : 'info'" size="mini">
                      {{ stage.enabled ? '启用' : '禁用' }}
                    </el-tag>
                    <el-tag 
                      v-if="stage.depends_on && stage.depends_on.length > 0" 
                      type="warning" 
                      size="mini"
                      style="margin-left: 8px;"
                    >
                      依赖: {{ stage.depends_on.join(', ') }}
                    </el-tag>
                  </div>
                  <div class="stage-steps">
                    <el-tag 
                      v-for="(step, sIndex) in (stage.steps || stage.jobs || [])" 
                      :key="sIndex" 
                      size="small"
                      style="margin-right: 8px; margin-top: 8px;"
                    >
                      <i class="el-icon-document" /> {{ step.name }}
                      <span v-if="step.image" style="color: #909399;"> ({{ step.image }})</span>
                    </el-tag>
                  </div>
                </div>
              </el-timeline-item>
            </el-timeline>
          </div>

          <!-- 构建变量 -->
          <div v-if="pipeline.variables && Object.keys(pipeline.variables).length > 0" class="pipeline-section" style="margin-top: 30px;">
            <h4><i class="el-icon-document" /> 构建变量</h4>
            
            <!-- 构建保留策略 -->
            <div v-if="hasRetentionPolicy" class="retention-policy-card">
              <div class="policy-header">
                <i class="el-icon-time" style="color: #409EFF;" />
                <span>构建保留策略</span>
              </div>
              <div class="policy-content">
                <el-row :gutter="20">
                  <el-col :span="12">
                    <div class="policy-item">
                      <div class="policy-label">最大保存天数</div>
                      <div class="policy-value">{{ getRetentionDays }} 天</div>
                    </div>
                  </el-col>
                  <el-col :span="12">
                    <div class="policy-item">
                      <div class="policy-label">最大保存记录数</div>
                      <div class="policy-value">{{ getRetentionCount }} 条</div>
                    </div>
                  </el-col>
                </el-row>
                <div class="policy-tip">
                  <i class="el-icon-info" />
                  系统会定期清理超出保留策略的构建记录
                </div>
              </div>
            </div>

            <!-- 其他变量 -->
            <div v-if="hasOtherVariables" class="variables-container">
              <div v-for="(value, key) in otherVariables" :key="key" class="variable-item">
                <code class="variable-code">{{ key }}={{ value }}</code>
              </div>
            </div>
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <!-- 触发构建对话框 -->
    <el-dialog
      title="触发构建"
      :visible.sync="buildDialogVisible"
      width="500px"
    >
      <el-form :model="buildForm" label-width="100px">
        <el-form-item label="分支">
          <el-input v-model="buildForm.branch" placeholder="main" />
        </el-form-item>
        <el-form-item label="构建变量">
          <el-input
            v-model="buildForm.variables"
            type="textarea"
            :rows="5"
            placeholder="KEY1=VALUE1&#10;KEY2=VALUE2"
          />
          <div class="form-tip">每行一个变量，格式：KEY=VALUE</div>
        </el-form-item>
      </el-form>
      <div slot="footer">
        <el-button @click="buildDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitBuild" :loading="triggering">
          开始构建
        </el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { getPipeline } from '@/api/project/pipeline'
import { getBuilds, triggerBuild, cancelBuild } from '@/api/project/pipeline'

export default {
  name: 'PipelineDetail',
  computed: {
    ...mapGetters(['hasPermission']),
    
    hasRetentionPolicy() {
      return this.pipeline.variables && 
        (this.pipeline.variables.BUILD_RETENTION_DAYS || this.pipeline.variables.BUILD_RETENTION_COUNT)
    },
    
    getRetentionDays() {
      if (this.pipeline.variables && this.pipeline.variables.BUILD_RETENTION_DAYS) {
        return parseInt(this.pipeline.variables.BUILD_RETENTION_DAYS)
      }
      return 30
    },
    
    getRetentionCount() {
      if (this.pipeline.variables && this.pipeline.variables.BUILD_RETENTION_COUNT) {
        return parseInt(this.pipeline.variables.BUILD_RETENTION_COUNT)
      }
      return 50
    },
    
    hasOtherVariables() {
      return Object.keys(this.otherVariables).length > 0
    },
    
    otherVariables() {
      if (!this.pipeline.variables) return {}
      const filtered = {}
      for (const [key, value] of Object.entries(this.pipeline.variables)) {
        if (key !== 'BUILD_RETENTION_DAYS' && key !== 'BUILD_RETENTION_COUNT') {
          filtered[key] = value
        }
      }
      return filtered
    }
  },
  data() {
    return {
      pipelineId: null,
      pipeline: {},
      activeTab: 'builds',
      buildList: [],
      buildTotal: 0,
      buildLoading: false,
      buildQueryParams: {
        page: 1,
        per_page: 20
      },
      buildDialogVisible: false,
      buildForm: {
        branch: 'main',
        variables: ''
      },
      triggering: false
    }
  },
  created() {
    this.pipelineId = parseInt(this.$route.params.id)
    this.fetchPipelineDetail()
    this.fetchBuilds()
  },
  methods: {
    async fetchPipelineDetail() {
      try {
        this.pipeline = await getPipeline(this.pipelineId)
      } catch (error) {
        console.error(error)
        this.$message.error('加载流水线详情失败')
        this.$router.push('/project/pipelines')
      }
    },

    async fetchBuilds() {
      this.buildLoading = true
      try {
        const params = {
          ...this.buildQueryParams,
          pipeline_id: this.pipelineId
        }
        const data = await getBuilds(params)
        this.buildList = data.items || []
        this.buildTotal = data.total || 0
      } catch (error) {
        console.error(error)
        this.$message.error('加载构建列表失败')
      } finally {
        this.buildLoading = false
      }
    },

    handleBuildSizeChange(val) {
      this.buildQueryParams.per_page = val
      this.fetchBuilds()
    },

    handleBuildCurrentChange(val) {
      this.buildQueryParams.page = val
      this.fetchBuilds()
    },

    handleBuildDetail(row) {
      this.$router.push(`/project/pipeline/${this.pipelineId}/build/${row.id}`)
    },

    handleTriggerBuild() {
      this.buildForm = {
        branch: 'main',
        variables: ''
      }
      this.buildDialogVisible = true
    },

    async submitBuild() {
      this.triggering = true
      try {
        // 解析变量
        const variables = {}
        if (this.buildForm.variables) {
          this.buildForm.variables.split('\n').forEach(line => {
            const [key, ...values] = line.split('=')
            if (key && values.length > 0) {
              variables[key.trim()] = values.join('=').trim()
            }
          })
        }

        const params = {
          pipeline_id: this.pipelineId,
          branch: this.buildForm.branch || 'main',
          variables: variables
        }

        const data = await triggerBuild(params)
        this.$message.success(`构建已触发，Build #${data.build_number}`)
        this.buildDialogVisible = false
        
        // 刷新构建列表
        this.fetchBuilds()
        this.fetchPipelineDetail()
      } catch (error) {
        console.error(error)
        this.$message.error('触发构建失败')
      } finally {
        this.triggering = false
      }
    },

    async handleCancelBuild(row) {
      this.$confirm('确定取消此次构建吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async() => {
        try {
          await cancelBuild(row.id)
          this.$message.success('构建已取消')
          this.fetchBuilds()
        } catch (error) {
          console.error(error)
          this.$message.error('取消构建失败')
        }
      })
    },

    handleEdit() {
      // 返回流水线列表页，并触发编辑
      this.$router.push({
        path: '/project/pipelines',
        query: { edit: this.pipelineId }
      })
    },

    handleBack() {
      this.$router.push('/project/pipelines')
    },

    getBuildStatusType(status) {
      const statusMap = {
        success: 'success',
        failure: 'danger',
        error: 'danger',
        running: 'warning',
        pending: 'info',
        killed: 'info'
      }
      return statusMap[status] || 'info'
    },

    getBuildStatusText(status) {
      const textMap = {
        success: '成功',
        failure: '失败',
        error: '错误',
        running: '运行中',
        pending: '等待中',
        killed: '已取消'
      }
      return textMap[status] || status
    },

    formatDuration(duration) {
      if (!duration) return '-'
      const minutes = Math.floor(duration / 60)
      const seconds = duration % 60
      if (minutes > 0) {
        return `${minutes}分${seconds}秒`
      }
      return `${seconds}秒`
    },

    formatTimestamp(timestamp) {
      if (!timestamp) return ''
      const date = new Date(timestamp * 1000)
      return date.toLocaleString('zh-CN')
    }
  }
}
</script>

<style scoped lang="scss">
.pipeline-header {
  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;

    .pipeline-info {
      flex: 1;

      .pipeline-title {
        h2 {
          margin: 0;
          font-size: 24px;
          color: #303133;
        }
      }
    }

    .pipeline-actions {
      display: flex;
      gap: 10px;
    }
  }

  .stat-item {
    text-align: center;
    padding: 15px;
    background-color: #f5f7fa;
    border-radius: 4px;

    .stat-label {
      font-size: 14px;
      color: #909399;
      margin-bottom: 8px;
    }

    .stat-value {
      font-size: 24px;
      font-weight: bold;
      color: #303133;
    }
  }
}

.pipeline-section {
  h4 {
    color: #303133;
    font-size: 16px;
    margin-bottom: 15px;

    i {
      margin-right: 8px;
      color: #409EFF;
    }
  }

  .stage-item {
    .stage-header {
      display: flex;
      align-items: center;
      margin-bottom: 10px;

      .stage-name {
        font-weight: bold;
        font-size: 15px;
        margin-right: 10px;
      }
    }

    .stage-steps {
      margin-left: 10px;
    }
  }
}

.retention-policy-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 8px;
  padding: 20px;
  color: white;
  margin-bottom: 20px;

  .policy-header {
    display: flex;
    align-items: center;
    font-size: 16px;
    font-weight: bold;
    margin-bottom: 15px;

    i {
      font-size: 20px;
      margin-right: 10px;
    }
  }

  .policy-content {
    .policy-item {
      background: rgba(255, 255, 255, 0.2);
      border-radius: 6px;
      padding: 15px;
      text-align: center;

      .policy-label {
        font-size: 13px;
        opacity: 0.9;
        margin-bottom: 8px;
      }

      .policy-value {
        font-size: 24px;
        font-weight: bold;
      }
    }

    .policy-tip {
      margin-top: 15px;
      font-size: 12px;
      opacity: 0.9;
      display: flex;
      align-items: center;

      i {
        margin-right: 5px;
      }
    }
  }
}

.variables-container {
  display: flex;
  flex-direction: column;
  gap: 10px;

  .variable-item {
    background-color: #f5f7fa;
    padding: 10px 15px;
    border-radius: 4px;
    border: 1px solid #e4e7ed;

    .variable-code {
      font-family: 'Courier New', Consolas, monospace;
      font-size: 14px;
      color: #606266;
      background-color: #fff;
      padding: 5px 10px;
      border-radius: 3px;
      border: 1px solid #dcdfe6;
    }
  }
}

.pagination-container {
  margin-top: 20px;
  text-align: right;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>
