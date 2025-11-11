<template>
  <div class="app-container">
    <el-card shadow="never">
      <div slot="header" class="header">
        <div>
          <span><i class="el-icon-edit" /> Pipeline 配置编辑器</span>
          <el-tag v-if="project" size="small" style="margin-left: 10px;">
            {{ project.display_name || project.name }}
          </el-tag>
          <el-tag type="info" size="small" style="margin-left: 10px;">
            Woodpecker 兼容语法
          </el-tag>
        </div>
        <div>
          <el-button @click="handleBack">返回</el-button>
          <el-button 
            type="primary" 
            icon="el-icon-check"
            :loading="saving"
            @click="handleSave"
          >
            保存配置
          </el-button>
        </div>
      </div>

      <!-- 流水线变量配置 -->
      <el-card shadow="never" style="margin-bottom: 15px;">
        <div slot="header" class="clearfix">
          <span><i class="el-icon-setting" /> 流水线变量</span>
          <el-button style="float: right; padding: 3px 0" type="text" @click="addVariable">
            <i class="el-icon-plus" /> 添加变量
          </el-button>
        </div>
        <div v-if="variables && Object.keys(variables).length > 0">
          <el-form label-width="150px">
            <el-form-item
              v-for="(value, key) in variables"
              :key="key"
              :label="key"
            >
              <el-input
                v-model="variables[key]"
                placeholder="变量值"
                style="width: calc(100% - 50px); margin-right: 10px;"
              />
              <el-button
                type="danger"
                icon="el-icon-delete"
                size="small"
                circle
                @click="deleteVariable(key)"
              />
            </el-form-item>
          </el-form>
        </div>
        <el-empty v-else description="暂无变量，点击右上角添加" :image-size="80" />
      </el-card>

      <!-- YAML 编辑器工具栏 -->
      <div class="editor-toolbar">
        <el-button-group>
          <el-button size="small" icon="el-icon-view" @click="formatYaml">
            格式化
          </el-button>
        </el-button-group>
      </div>

      <!-- YAML 编辑器 -->
      <div ref="yamlEditorContainer" class="yaml-editor-wrapper" />
    </el-card>

  </div>
</template>

<script>
import { getProject } from '@/api/project/project'
import { getPipeline, updatePipeline } from '@/api/project/pipeline'
import YAML from 'js-yaml'
import CodeMirror from 'codemirror'
import 'codemirror/lib/codemirror.css'
import 'codemirror/theme/monokai.css'
import 'codemirror/mode/yaml/yaml.js'
import 'codemirror/addon/edit/closebrackets.js'
import 'codemirror/addon/edit/matchbrackets.js'
import 'codemirror/addon/selection/active-line.js'

export default {
  name: 'PipelineEditor',
  data() {
    return {
      project: null,
      pipelineId: null,
      yamlContent: '',
      saving: false,
      codemirror: null,
      variables: {} // 流水线变量
    }
  },
  computed: {
    projectId() {
      return this.$route.params.id
    }
  },
  created() {
    this.loadProject()
  },
  mounted() {
    this.$nextTick(() => {
      this.initCodeMirror()
    })
  },
  beforeDestroy() {
    if (this.codemirror) {
      const element = this.codemirror.getWrapperElement()
      if (element && element.parentNode) {
        element.parentNode.removeChild(element)
      }
      this.codemirror = null
    }
  },
  methods: {
    initCodeMirror() {
      if (!this.$refs.yamlEditorContainer) return

      this.codemirror = CodeMirror(this.$refs.yamlEditorContainer, {
        value: this.yamlContent || '',
        mode: 'yaml',
        theme: 'monokai',
        lineNumbers: true,
        lineWrapping: true,
        matchBrackets: true,
        autoCloseBrackets: true,
        styleActiveLine: true,
        indentUnit: 2,
        tabSize: 2,
        indentWithTabs: false,
        extraKeys: {
          'Tab': (cm) => {
            if (cm.somethingSelected()) {
              cm.indentSelection('add')
            } else {
              cm.replaceSelection('  ', 'end')
            }
          }
        }
      })

      this.codemirror.on('change', (cm) => {
        this.yamlContent = cm.getValue()
      })
    },

    async loadProject() {
      try {
        this.project = await getProject(this.projectId)
        // 加载项目的 Pipeline
        if (this.project.pipeline && this.project.pipeline.id) {
          this.pipelineId = this.project.pipeline.id
          await this.loadPipeline()
        } else {
          // 如果没有 Pipeline，加载默认模板
          this.loadDefaultTemplate()
        }
      } catch (error) {
        this.$message.error('获取项目信息失败')
      }
    },

    async loadPipeline() {
      try {
        const pipeline = await getPipeline(this.pipelineId)
        
        // 加载变量
        this.variables = pipeline.variables || {}
        
        // 将 Pipeline 配置转换为 YAML（不包含 variables，因为单独管理）
        const config = {
          stages: pipeline.stages || []
        }
        
        if (pipeline.timeout) {
          config.timeout = pipeline.timeout
        }

        this.yamlContent = YAML.dump(config, { indent: 2, lineWidth: -1 })
        
        if (this.codemirror) {
          this.codemirror.setValue(this.yamlContent)
        }
      } catch (error) {
        this.$message.error('加载 Pipeline 配置失败')
        console.error(error)
      }
    },

    loadDefaultTemplate() {
      // 初始化默认变量
      const repoUrl = this.project?.repo_url || 'https://github.com/example/repo.git'
      const appName = this.project?.name || 'app'
      
      this.variables = {
        REPO_URL: repoUrl,
        APP_NAME: appName
      }
      
      // 设置一个简单的默认 YAML
      const defaultYaml = `# Pipeline Configuration (Woodpecker Compatible)
# 
# 变量配置：
#   - 在上方"流水线变量"区域配置项目变量（如 REPO_URL, APP_NAME）
#   - 在"凭证管理"页面配置敏感信息（如 Docker 认证）
# 
# 凭证使用规则：
#   1. 创建凭证：名称为 acr_aliyuncs，类型为 Docker Registry
#   2. 自动生成环境变量：
#      - ACR_ALIYUNCS_DOCKER_REGISTRY (例如: registry.cn-hangzhou.aliyuncs.com)
#      - ACR_ALIYUNCS_DOCKER_USERNAME
#      - ACR_ALIYUNCS_DOCKER_PASSWORD
#   3. 在 Pipeline 中使用这些变量构建镜像地址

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

  - name: docker
    depends_on:
      - build
    steps:
      # 使用 Woodpecker 官方 Docker Buildx 插件，自动处理登录和构建
      - name: docker-build-push
        image: woodpeckerci/plugin-docker-buildx:latest
        privileged: true
        settings:
          repo: \${ACR_ALIYUNCS_DOCKER_REGISTRY}/\${APP_NAME}
          registry: \${ACR_ALIYUNCS_DOCKER_REGISTRY}
          username: \${ACR_ALIYUNCS_DOCKER_USERNAME}
          password: \${ACR_ALIYUNCS_DOCKER_PASSWORD}
          tags:
            - \${COMMIT_ID}
            - latest
          platforms: linux/amd64,linux/arm64
          dockerfile: Dockerfile
          context: .
        secrets:
          - acr_aliyuncs
        when:
          branch: [main, master]
          event: push
`
      this.yamlContent = defaultYaml
      if (this.codemirror) {
        this.codemirror.setValue(defaultYaml)
      }
    },

    formatYaml() {
      try {
        const config = YAML.load(this.yamlContent)
        const formatted = YAML.dump(config, { indent: 2, lineWidth: -1 })
        this.yamlContent = formatted
        if (this.codemirror) {
          this.codemirror.setValue(formatted)
        }
        this.$message.success('格式化成功')
      } catch (error) {
        this.$message.error('YAML 格式错误，无法格式化')
      }
    },

    async handleSave() {
      // 验证 YAML
      try {
        if (!this.yamlContent.trim()) {
          this.$message.error('配置内容不能为空')
          return
        }

        const config = YAML.load(this.yamlContent)
        
        if (!config.stages || !Array.isArray(config.stages)) {
          this.$message.error('配置必须包含 stages 数组')
          return
        }

        this.saving = true

        // 保存配置（包含变量）
        await updatePipeline(this.pipelineId, {
          yaml_config: this.yamlContent,
          variables: this.variables
        })

        this.$message.success('Pipeline 配置保存成功')
        
        // 返回项目详情页
        setTimeout(() => {
          this.$router.push(`/project/${this.projectId}`)
        }, 1000)
      } catch (error) {
        this.$message.error(`保存失败: ${error.message || '未知错误'}`)
        console.error(error)
      } finally {
        this.saving = false
      }
    },

    handleBack() {
      this.$router.push(`/project/${this.projectId}`)
    },

    // 添加变量
    addVariable() {
      this.$prompt('请输入变量名', '添加变量', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputPattern: /^[A-Z_][A-Z0-9_]*$/,
        inputErrorMessage: '变量名只能包含大写字母、数字和下划线，且不能以数字开头'
      }).then(({ value }) => {
        if (this.variables[value]) {
          this.$message.warning('变量已存在')
          return
        }
        this.$set(this.variables, value, '')
      }).catch(() => {})
    },

    // 删除变量
    deleteVariable(key) {
      this.$confirm(`确认删除变量 ${key}？`, '提示', {
        type: 'warning'
      }).then(() => {
        this.$delete(this.variables, key)
        this.$message.success('删除成功')
      }).catch(() => {})
    }
  }
}
</script>

<style scoped lang="scss">
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.editor-toolbar {
  display: flex;
  align-items: center;
  margin-bottom: 15px;
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.yaml-editor-wrapper {
  border: 1px solid #DCDFE6;
  border-radius: 4px;
  overflow: hidden;
  
  ::v-deep .CodeMirror {
    height: calc(100vh - 400px);
    min-height: 500px;
    font-size: 14px;
    line-height: 1.6;
  }
}
</style>
