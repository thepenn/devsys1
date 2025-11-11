<template>
  <div class="app-container">
    <div class="filter-container">
      <el-input
        v-model="queryParams.name"
        placeholder="流水线名称"
        style="width: 200px;"
        class="filter-item"
        clearable
        @keyup.enter.native="handleFilter"
      />
      <el-select
        v-model="queryParams.enabled"
        placeholder="状态"
        clearable
        style="width: 120px"
        class="filter-item"
      >
        <el-option label="启用" :value="true" />
        <el-option label="禁用" :value="false" />
      </el-select>
      <el-button class="filter-item" type="primary" icon="el-icon-search" @click="handleFilter">
        搜索
      </el-button>
      <el-button class="filter-item" type="primary" icon="el-icon-plus" @click="handleCreate">
        新建流水线
      </el-button>
    </div>

    <el-table
      v-loading="loading"
      :data="pipelineList"
      border
      fit
      highlight-current-row
      style="width: 100%;"
    >
      <el-table-column label="ID" prop="id" align="center" min-width="60" show-overflow-tooltip />
      
      <el-table-column label="流水线名称" min-width="120" show-overflow-tooltip>
        <template v-slot="scope">
          <router-link :to="`/project/pipeline/${scope.row.id}`" class="link-type">
            {{ scope.row.name }}
          </router-link>
        </template>
      </el-table-column>

      <el-table-column label="描述" min-width="150" show-overflow-tooltip>
        <template v-slot="scope">
          <span style="color: #606266;">{{ scope.row.description || '-' }}</span>
        </template>
      </el-table-column>

      <el-table-column label="仓库/标识" min-width="160" show-overflow-tooltip>
        <template v-slot="scope">
          <span>{{ scope.row.repository || '-' }}</span>
        </template>
      </el-table-column>

      <el-table-column label="状态" min-width="70" align="center">
        <template v-slot="scope">
          <el-switch
            v-model="scope.row.enabled"
            active-color="#13ce66"
            inactive-color="#ff4949"
            @change="handleStatusChange(scope.row)"
          />
        </template>
      </el-table-column>

      <el-table-column label="保留天数" min-width="90" align="center" show-overflow-tooltip>
        <template v-slot="scope">
          {{ getRetentionDays(scope.row) }} 天
        </template>
      </el-table-column>

      <el-table-column label="保留记录数" min-width="100" align="center" show-overflow-tooltip>
        <template v-slot="scope">
          {{ getRetentionCount(scope.row) }} 条
        </template>
      </el-table-column>

      <el-table-column label="执行统计" min-width="180" align="center" show-overflow-tooltip>
        <template v-slot="scope">
          <div style="font-size: 12px;">
            <span style="color: #67C23A;">成功: {{ scope.row.success_count || 0 }}</span>
            <el-divider direction="vertical" />
            <span style="color: #F56C6C;">失败: {{ scope.row.failure_count || 0 }}</span>
            <el-divider direction="vertical" />
            <span style="color: #909399;">总计: {{ scope.row.total_executions || 0 }}</span>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="最后执行时间" min-width="140" align="center" show-overflow-tooltip>
        <template v-slot="scope">
          {{ scope.row.last_executed_at ? formatTimestamp(scope.row.last_executed_at) : '-' }}
        </template>
      </el-table-column>

      <el-table-column label="操作" align="center" width="240" fixed="right">
        <template v-slot="scope">
          <el-button type="text" size="small" @click="handleView(scope.row)">
            查看
          </el-button>
          <el-button type="text" size="small" @click="handleEdit(scope.row)">
            编辑
          </el-button>
          <el-button type="text" size="small" @click="handleTrigger(scope.row)">
            构建
          </el-button>
          <el-button type="text" size="small" style="color: #F56C6C;" @click="handleDelete(scope.row)">
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <pagination
      v-show="total > 0"
      :total="total"
      :page.sync="queryParams.page"
      :limit.sync="queryParams.per_page"
      @pagination="fetchData"
    />

    <!-- 编辑流水线配置对话框 -->
    <el-dialog
      :title="dialogTitle"
      :visible.sync="dialogVisible"
      width="90%"
      top="5vh"
      :close-on-click-modal="false"
      class="pipeline-dialog"
    >
      <el-row :gutter="20">
        <!-- 左侧：基本信息 -->
        <el-col :span="8">
          <el-form ref="form" :model="form" :rules="rules" label-width="100px">
            <el-form-item label="流水线名称" prop="name">
              <el-input v-model="form.name" placeholder="请输入流水线名称" />
            </el-form-item>
            
            <el-form-item label="显示名称">
              <el-input v-model="form.display_name" placeholder="显示名称（可选）" />
            </el-form-item>
            
            <el-form-item label="描述">
              <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入描述" />
            </el-form-item>

            <el-form-item label="仓库/标识">
              <el-input
                v-model="form.repository"
                placeholder="例如 https://github.com/user/repo.git 或任意标识"
              />
              <div class="form-tip">用于变量 PIPELINE_REPOSITORY，可选</div>
            </el-form-item>

            <el-form-item label="是否启用">
              <el-switch v-model="form.enabled" />
            </el-form-item>
          </el-form>
        </el-col>

        <!-- 右侧：YAML 配置 -->
        <el-col :span="16">
          <div class="yaml-section">
            <div class="yaml-header">
              <span style="font-size: 16px; font-weight: bold;">流水线配置 (YAML)</span>
              <el-button size="small" icon="el-icon-view" @click="formatYaml">格式化</el-button>
            </div>
            
            <div class="yaml-editor-wrapper">
              <textarea
                ref="yamlEditor"
                v-model="form.yamlConfig"
                class="yaml-textarea"
                placeholder="请输入 YAML 配置"
              />
            </div>
          </div>
        </el-col>
      </el-row>

      <div slot="footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </div>
    </el-dialog>

    <!-- 触发构建对话框 -->
    <el-dialog
      title="触发构建"
      :visible.sync="triggerDialogVisible"
      width="600px"
    >
      <el-form label-width="100px">
        <el-form-item label="分支">
          <el-input v-model="triggerForm.branch" placeholder="main" />
        </el-form-item>
        <el-form-item label="构建变量">
          <el-input
            v-model="triggerForm.variables"
            type="textarea"
            :rows="5"
            placeholder="KEY1=VALUE1&#10;KEY2=VALUE2"
          />
          <div class="form-tip">每行一个变量，格式：KEY=VALUE</div>
        </el-form-item>
      </el-form>
      <div slot="footer">
        <el-button @click="triggerDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="triggering" @click="handleConfirmTrigger">触发</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import Pagination from '@/components/Pagination'
import { getPipelines, getPipeline, createPipeline, updatePipeline, deletePipeline, triggerBuild } from '@/api/project/pipeline'
import YAML from 'js-yaml'

export default {
  name: 'PipelineList',
  components: { Pagination },
  data() {
    return {
      loading: false,
      pipelineList: [],
      total: 0,
      queryParams: {
        page: 1,
        per_page: 20,
        name: '',
        enabled: null
      },
      dialogVisible: false,
      dialogTitle: '',
      form: {
        id: null,
        name: '',
        display_name: '',
        description: '',
        repository: '',
        enabled: true,
        yamlConfig: ''
      },
      rules: {
        name: [
          { required: true, message: '请输入流水线名称', trigger: 'blur' }
        ]
      },
      submitting: false,
      triggerDialogVisible: false,
      triggerForm: {
        pipeline_id: null,
        branch: 'main',
        variables: ''
      },
      triggering: false
    }
  },
  created() {
    this.fetchData()
  },
  methods: {
    async fetchData() {
      this.loading = true
      try {
        const data = await getPipelines(this.queryParams)
        // 后端返回格式: { pipelines: { total, items } }
        this.pipelineList = data.pipelines.items || []
        this.total = data.pipelines.total || 0
        
        // 支持从详情页返回时直接打开编辑对话框
        if (this.$route.query.edit) {
          const editId = parseInt(this.$route.query.edit)
          const row = this.pipelineList.find(p => p.id === editId)
          if (row) {
            this.$nextTick(() => {
              this.handleEdit(row)
            })
            // 清除 query 参数
            this.$router.replace({ query: {} })
          }
        }
      } catch (error) {
        console.error(error)
        this.$message.error('获取流水线列表失败')
      } finally {
        this.loading = false
      }
    },

    handleFilter() {
      this.queryParams.page = 1
      this.fetchData()
    },

    handleCreate() {
      this.dialogTitle = '新建流水线'
      // 加载默认 YAML 模板（变量在 YAML 中配置）
      const defaultYaml = `# Pipeline Configuration (Woodpecker Compatible)

# 全局变量
variables:
  BUILD_RETENTION_DAYS: "30"
  BUILD_RETENTION_COUNT: "50"
  TIMEOUT: "3600"

# 流水线阶段
stages:
  - name: clone
    steps:
      - name: clone-code
        image: alpine/git:latest
        commands:
          - git clone -v --progress --depth 1 --branch \${CI_COMMIT_BRANCH} \${REPO_URL} .
          - echo "COMMIT_ID=$(git rev-parse HEAD)" >> /workspace/.env

  - name: build
    depends_on:
      - clone
    steps:
      - name: build-app
        image: golang:1.21-alpine
        commands:
          - source /workspace/.env || true
          - echo "Building with commit: \${COMMIT_ID}"
          - go build -v -o app .
`

      this.form = {
        id: null,
        name: '',
        display_name: '',
        description: '',
        repository: '',
        enabled: true,
        yamlConfig: defaultYaml
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.form.clearValidate()
      })
    },

    async handleEdit(row) {
      this.dialogTitle = '编辑流水线'
      this.loading = true
      
      try {
        // 加载完整的流水线配置
        const pipeline = await getPipeline(row.id)
        
        // 将 pipeline 配置转换为 YAML（包含 variables 和 stages）
        let yamlConfig = ''
        const config = {}
        
        // 添加全局变量
        if (pipeline.variables && Object.keys(pipeline.variables).length > 0) {
          config.variables = pipeline.variables
        }
        
        // 添加 stages
        if (pipeline.stages && pipeline.stages.length > 0) {
          config.stages = pipeline.stages
        }
        
        // 添加 timeout（如果有且不在 variables 中）
        if (pipeline.timeout && !(pipeline.variables && pipeline.variables.TIMEOUT)) {
          config.timeout = pipeline.timeout
        }
        
        yamlConfig = YAML.dump(config, { indent: 2, lineWidth: -1 })

        this.form = {
          id: pipeline.id,
          name: pipeline.name,
          display_name: pipeline.display_name || '',
          description: pipeline.description || '',
          repository: pipeline.repository || '',
          enabled: pipeline.enabled,
          yamlConfig: yamlConfig
        }
        
        this.dialogVisible = true
      } catch (error) {
        console.error(error)
        this.$message.error('加载流水线配置失败')
      } finally {
        this.loading = false
      }
    },

    handleView(row) {
      // 跳转到流水线详情页查看构建历史
      this.$router.push(`/project/pipeline/${row.id}`)
    },

    async handleStatusChange(row) {
      try {
        await updatePipeline(row.id, { enabled: row.enabled })
        this.$message.success('状态更新成功')
      } catch (error) {
        console.error(error)
        this.$message.error('状态更新失败')
        row.enabled = !row.enabled
      }
    },

    async handleSubmit() {
      this.$refs.form.validate(async(valid) => {
        if (!valid) return

        this.submitting = true
        try {
          // 解析 YAML 配置验证格式并提取 variables
          let variables = {}
          if (this.form.yamlConfig && this.form.yamlConfig.trim()) {
            try {
              const yamlData = YAML.load(this.form.yamlConfig)
              
              // 从 YAML 中提取 variables 字段
              if (yamlData && yamlData.variables) {
                variables = yamlData.variables
              }
            } catch (error) {
              this.$message.error('YAML 格式错误，请检查配置')
              this.submitting = false
              return
            }
          }

          const payload = {
            name: this.form.name,
            display_name: this.form.display_name,
            description: this.form.description,
            repository: this.form.repository ? this.form.repository.trim() : '',
            enabled: this.form.enabled,
            yaml_config: this.form.yamlConfig, // 发送原始 YAML（包含 variables）
            variables: variables // 从 YAML 中提取的 variables，后端会保存到 pipeline.Variables
          }

          if (this.form.id) {
            // 更新现有流水线
            await updatePipeline(this.form.id, payload)
            this.$message.success('流水线更新成功')
            this.dialogVisible = false
            this.fetchData()
          } else {
            // 创建新流水线（一步完成：基础信息 + YAML 配置）
            const result = await createPipeline(payload)
            this.$message.success('流水线创建成功')
            this.dialogVisible = false
            this.fetchData()
            
            // 提示用户可以查看详情
            if (result && result.id) {
              this.$notify({
                title: '成功',
                message: '流水线已创建，可以开始使用了',
                type: 'success',
                duration: 3000
              })
            }
          }
        } catch (error) {
          console.error(error)
          this.$message.error(this.form.id ? '更新失败' : '创建失败')
        } finally {
          this.submitting = false
        }
      })
    },

    handleDelete(row) {
      this.$confirm(`确定删除流水线 "${row.name}" 吗？`, '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async() => {
        try {
          await deletePipeline(row.id)
          this.$message.success('删除成功')
          this.fetchData()
        } catch (error) {
          console.error(error)
          this.$message.error('删除失败')
        }
      })
    },

    handleTrigger(row) {
      this.triggerForm = {
        pipeline_id: row.id,
        branch: 'main',
        variables: ''
      }
      this.triggerDialogVisible = true
    },

    async handleConfirmTrigger() {
      this.triggering = true
      try {
        // 获取流水线信息
        const pipeline = this.pipelineList.find(p => p.id === this.triggerForm.pipeline_id)
        if (!pipeline) {
          this.$message.error('流水线不存在')
          return
        }

        // 解析变量
        const variables = {}
        if (this.triggerForm.variables) {
          this.triggerForm.variables.split('\n').forEach(line => {
            const [key, ...values] = line.split('=')
            if (key && values.length > 0) {
              variables[key.trim()] = values.join('=').trim()
            }
          })
        }

        const payload = {
          pipeline_id: pipeline.id,
          branch: this.triggerForm.branch || 'main',
          variables: variables
        }

        const data = await triggerBuild(payload)
        this.$message.success('构建已触发')
        this.triggerDialogVisible = false

        // 跳转到构建详情
        if (data && data.id) {
          this.$router.push(`/project/pipeline/${pipeline.id}/build/${data.id}`)
        }
      } catch (error) {
        console.error(error)
        this.$message.error(error.message || '触发构建失败')
      } finally {
        this.triggering = false
      }
    },

    getRetentionDays(row) {
      if (row.variables && row.variables.BUILD_RETENTION_DAYS) {
        return parseInt(row.variables.BUILD_RETENTION_DAYS)
      }
      return 30 // 默认值
    },

    getRetentionCount(row) {
      if (row.variables && row.variables.BUILD_RETENTION_COUNT) {
        return parseInt(row.variables.BUILD_RETENTION_COUNT)
      }
      return 50 // 默认值
    },

    formatTimestamp(timestamp) {
      if (!timestamp) return '-'
      const date = new Date(timestamp * 1000)
      return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
      })
    },

    formatYaml() {
      try {
        const config = YAML.load(this.form.yamlConfig)
        const formatted = YAML.dump(config, { indent: 2, lineWidth: -1 })
        this.form.yamlConfig = formatted
        this.$message.success('格式化成功')
      } catch (error) {
        this.$message.error('YAML 格式错误，无法格式化')
      }
    }
  }
}
</script>

<style scoped lang="scss">
.filter-container {
  padding: 10px 0;
  margin-bottom: 10px;

  .filter-item {
    margin-right: 10px;
    margin-bottom: 10px;
  }
}

.link-type {
  color: #409EFF;
  text-decoration: none;

  &:hover {
    text-decoration: underline;
  }
}

.description {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.pipeline-dialog {
  ::v-deep .el-dialog__body {
    max-height: 80vh;
    overflow-y: auto;
  }
}

.yaml-section {
  height: 100%;
  display: flex;
  flex-direction: column;

  .yaml-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
    padding-bottom: 10px;
    border-bottom: 1px solid #e4e7ed;
  }

  .yaml-editor-wrapper {
    flex: 1;
    border: 1px solid #dcdfe6;
    border-radius: 4px;
    overflow: hidden;

    .yaml-textarea {
      width: 100%;
      height: 550px;
      padding: 15px;
      border: none;
      outline: none;
      resize: none;
      font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', 'source-code-pro', monospace;
      font-size: 14px;
      line-height: 1.6;
      background-color: #1e1e1e;
      color: #d4d4d4;

      &::placeholder {
        color: #888;
      }
    }
  }
}
</style>
