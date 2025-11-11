<template>
  <div class="app-container">
    <!-- 项目头部 -->
    <el-card class="project-header" shadow="never">
      <div class="header-content">
        <div class="project-info">
          <div class="project-title">
            <div>
              <h2>{{ project.display_name || project.name }}</h2>
              <p style="color: #909399; margin: 5px 0;">{{ project.description }}</p>
              <el-tag v-if="project.language" size="small" type="info">
                {{ getLanguageText(project.language) }}
              </el-tag>
            </div>
          </div>
        </div>
        <div class="project-actions">
          <el-button 
            v-if="hasPermission('pro_pipelines_list')"
            type="primary" 
            icon="el-icon-video-play" 
            @click="handleTriggerBuild"
          >
            触发构建
          </el-button>
          <el-button 
            v-if="hasPermission('pro_projects_update')"
            icon="el-icon-setting" 
            @click="handleSettings"
          >
            项目设置
          </el-button>
        </div>
      </div>
      
      <!-- 项目统计 -->
      <el-row :gutter="20" style="margin-top: 20px;">
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">总构建次数</div>
            <div class="stat-value">{{ stats.total_builds || 0 }}</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">成功率</div>
            <div class="stat-value" style="color: #67C23A;">
              {{ stats.success_rate || 0 }}%
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">部署次数</div>
            <div class="stat-value">{{ project.deploy_count || 0 }}</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">最后部署</div>
            <div class="stat-value">
              {{ project.last_deploy_at ? formatTimestamp(project.last_deploy_at) : '从未' }}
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
              <i class="el-icon-branch" /> {{ scope.row.branch }}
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
            <span>CI/CD 配置</span>
            <el-button 
              v-if="hasPermission('pro_pipelines_update')"
              style="float: right; padding: 3px 0" 
              type="text" 
              icon="el-icon-edit" 
              @click="handleEditPipeline"
            >
              编辑配置
            </el-button>
          </div>

          <!-- Pipeline Stages -->
          <div class="pipeline-section">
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
        <el-empty v-else description="暂无 Pipeline 配置" />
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
        <el-form-item label="Commit ID">
          <el-input v-model="buildForm.commit_id" placeholder="留空则使用最新提交" />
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
import { getProject } from '@/api/project/project'
import { getBuilds, triggerBuild, cancelBuild } from '@/api/project/pipeline'

export default {
  name: 'ProjectDetail',
  computed: {
    ...mapGetters(['hasPermission']),
    
    // 是否有保留策略配置
    hasRetentionPolicy() {
      return this.pipeline.variables && 
        (this.pipeline.variables.BUILD_RETENTION_DAYS || this.pipeline.variables.BUILD_RETENTION_COUNT)
    },
    
    // 获取保留天数
    getRetentionDays() {
      if (this.pipeline.variables && this.pipeline.variables.BUILD_RETENTION_DAYS) {
        return parseInt(this.pipeline.variables.BUILD_RETENTION_DAYS)
      }
      return 30 // 默认值
    },
    
    // 获取保留记录数
    getRetentionCount() {
      if (this.pipeline.variables && this.pipeline.variables.BUILD_RETENTION_COUNT) {
        return parseInt(this.pipeline.variables.BUILD_RETENTION_COUNT)
      }
      return 50 // 默认值
    },
    
    // 是否有其他变量
    hasOtherVariables() {
      return Object.keys(this.otherVariables).length > 0
    },
    
    // 其他变量（排除保留策略相关的）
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
      project: {},
      pipeline: {},
      buildList: [],
      buildTotal: 0,
      stats: {},
      activeTab: 'builds',
      buildLoading: false,
      buildQueryParams: {
        project_id: null,
        page: 1,
        per_page: 20
      },
      buildDialogVisible: false,
      buildForm: {
        branch: 'main',
        commit_id: ''
      },
      triggering: false
    }
  },
  created() {
    this.buildQueryParams.project_id = this.$route.params.id
    this.getProjectDetail() // Pipeline 会在这里一起加载
    this.getBuildList()
  },
  methods: {
    async getProjectDetail() {
      try {
        const response = await getProject(this.$route.params.id)
        this.project = response
        // Pipeline 已经通过一对一关系预加载了
        if (response.pipeline) {
          this.pipeline = response.pipeline
        }
      } catch (error) {
        this.$message.error('获取项目详情失败')
      }
    },
    
    async getBuildList() {
      this.buildLoading = true
      try {
        const response = await getBuilds(this.buildQueryParams)
        this.buildList = response.items || []
        this.buildTotal = response.total || 0
        
        // 计算统计数据
        this.calculateStats()
      } catch (error) {
        this.$message.error('获取构建列表失败')
      } finally {
        this.buildLoading = false
      }
    },
    
    calculateStats() {
      const total = this.buildTotal
      const success = this.buildList.filter(b => b.status === 'success').length
      this.stats = {
        total_builds: total,
        success_rate: total > 0 ? Math.round((success / total) * 100) : 0
      }
    },
    
    handleTriggerBuild() {
      this.buildForm = {
        branch: this.project.repo_branch || 'main',
        commit_id: ''
      }
      this.buildDialogVisible = true
    },
    
    async submitBuild() {
      this.triggering = true
      try {
        const params = {
          project_id: this.project.id,
          branch: this.buildForm.branch,
          variables: {
            REPO_URL: this.project.repo_url
          }
        }
        if (this.buildForm.commit_id) {
          params.commit_id = this.buildForm.commit_id
        }
        
        const response = await triggerBuild(params)
        this.$message.success(`构建已触发，Build #${response.build_number}`)
        this.buildDialogVisible = false
        this.getBuildList()
        
        // 跳转到构建详情
        this.$router.push({ path: `/project/${this.project.id}/build/${response.id}` })
      } catch (error) {
        this.$message.error('触发构建失败')
      } finally {
        this.triggering = false
      }
    },
    
    handleBuildDetail(row) {
      console.log('Build detail row:', row)
      console.log('Build ID:', row.id)
      console.log('Project ID:', this.project.id)
      if (!row.id) {
        this.$message.error('构建 ID 无效')
        return
      }
      this.$router.push({ path: `/project/${this.project.id}/build/${row.id}` })
    },
    
    handleCancelBuild(row) {
      this.$confirm('确认取消此次构建吗？', '提示', {
        type: 'warning'
      }).then(async() => {
        try {
          await cancelBuild(row.id)
          this.$message.success('构建已取消')
          this.getBuildList()
        } catch (error) {
          this.$message.error('取消构建失败')
        }
      }).catch(() => {})
    },
    
    handleSettings() {
      // TODO: 跳转到项目设置页面
      this.$message.info('项目设置功能开发中')
    },
    
    handleEditPipeline() {
      // 跳转到 Pipeline 编辑器
      const projectId = this.$route.params.id || this.project.id
      if (!projectId) {
        this.$message.error('项目ID不存在')
        return
      }
      const query = this.pipeline.id ? { pipeline_id: this.pipeline.id } : {}
      this.$router.push({ 
        path: `/project/${projectId}/pipeline/edit`,
        query
      })
    },
    
    handleBuildSizeChange(val) {
      this.buildQueryParams.per_page = val
      this.getBuildList()
    },
    
    handleBuildCurrentChange(val) {
      this.buildQueryParams.page = val
      this.getBuildList()
    },
    
    getLanguageText(language) {
      const texts = {
        golang: 'Golang',
        java: 'Java',
        nodejs: 'Node.js',
        python: 'Python'
      }
      return texts[language] || language
    },
    
    getBuildStatusType(status) {
      const types = {
        pending: 'info',
        running: 'primary',
        success: 'success',
        failed: 'danger',
        cancelled: 'warning'
      }
      return types[status] || 'info'
    },
    
    getBuildStatusText(status) {
      const texts = {
        pending: '等待中',
        running: '运行中',
        success: '成功',
        failed: '失败',
        cancelled: '已取消'
      }
      return texts[status] || status
    },
    
    formatTimestamp(timestamp) {
      if (!timestamp) return '-'
      const date = new Date(timestamp * 1000)
      return date.toLocaleString('zh-CN')
    },
    
    formatDuration(seconds) {
      if (!seconds || seconds === 0) return '-'
      if (seconds < 60) return `${seconds}秒`
      const minutes = Math.floor(seconds / 60)
      const secs = seconds % 60
      return `${minutes}分${secs}秒`
    }
  }
}
</script>

<style scoped>
.project-header {
  margin-bottom: 20px;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.project-title {
  display: flex;
  align-items: flex-start;
}

.project-title h2 {
  margin: 0;
  font-size: 24px;
}

.stat-item {
  text-align: center;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 4px;
}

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

.pipeline-section h4 {
  margin-bottom: 15px;
  color: #606266;
}

.stage-item {
  padding: 10px;
  background: #f9fafc;
  border-radius: 4px;
}

.stage-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.stage-name {
  font-weight: bold;
  font-size: 16px;
}

.stage-jobs {
  margin-top: 8px;
}

.variables-container {
  background: #f5f7fa;
  border-radius: 4px;
  padding: 12px;
}

.variable-item {
  margin-bottom: 8px;
}

.variable-item:last-child {
  margin-bottom: 0;
}

.variable-code {
  display: block;
  padding: 8px 12px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', 'source-code-pro', monospace;
  font-size: 13px;
  color: #303133;
  line-height: 1.5;
}

.pagination-container {
  margin-top: 20px;
  text-align: right;
}

/* 构建保留策略样式 */
.retention-policy-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 20px;
  color: white;
  box-shadow: 0 2px 12px rgba(102, 126, 234, 0.3);
}

.policy-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 500;
  margin-bottom: 16px;
  
  i {
    font-size: 20px;
  }
}

.policy-content {
  .policy-item {
    text-align: center;
    
    .policy-label {
      font-size: 12px;
      opacity: 0.9;
      margin-bottom: 8px;
    }
    
    .policy-value {
      font-size: 28px;
      font-weight: bold;
      text-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    }
  }
}

.policy-tip {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid rgba(255, 255, 255, 0.2);
  font-size: 12px;
  opacity: 0.9;
  display: flex;
  align-items: center;
  gap: 6px;
  
  i {
    font-size: 14px;
  }
}
</style>

