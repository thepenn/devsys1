<template>
  <div class="yaml-editor-container">
    <!-- 流水线变量配置 -->
    <el-card shadow="never" style="margin-bottom: 15px;">
      <div slot="header" class="clearfix">
        <span><i class="el-icon-setting" /> 流水线变量</span>
        <el-button style="float: right; padding: 3px 0" type="text" @click="addVariable">
          <i class="el-icon-plus" /> 添加变量
        </el-button>
      </div>
      <div v-if="internalVariables && Object.keys(internalVariables).length > 0" class="variables-list">
        <div v-for="(value, key) in internalVariables" :key="key" class="variable-item">
          <code class="variable-code">{{ key }}={{ value }}</code>
          <el-button
            type="danger"
            icon="el-icon-delete"
            size="mini"
            circle
            @click="deleteVariable(key)"
          />
        </div>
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
  </div>
</template>

<script>
import YAML from 'js-yaml'
import CodeMirror from 'codemirror'
import 'codemirror/lib/codemirror.css'
import 'codemirror/theme/monokai.css'
import 'codemirror/mode/yaml/yaml.js'
import 'codemirror/addon/edit/closebrackets.js'
import 'codemirror/addon/edit/matchbrackets.js'
import 'codemirror/addon/selection/active-line.js'

export default {
  name: 'PipelineYamlEditor',
  props: {
    value: {
      type: String,
      default: ''
    },
    variables: {
      type: Object,
      default: () => ({})
    },
    height: {
      type: String,
      default: '400px'
    }
  },
  data() {
    return {
      codemirror: null,
      internalYaml: '',
      internalVariables: {}
    }
  },
  watch: {
    value: {
      handler(newVal) {
        if (newVal !== this.internalYaml && this.codemirror) {
          this.codemirror.setValue(newVal || '')
          this.internalYaml = newVal
        }
      },
      immediate: true
    },
    variables: {
      handler(newVal) {
        this.internalVariables = { ...newVal }
      },
      deep: true,
      immediate: true
    }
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
        value: this.value || '',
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
        this.internalYaml = cm.getValue()
        this.$emit('input', this.internalYaml)
      })
    },

    formatYaml() {
      try {
        const config = YAML.load(this.internalYaml)
        const formatted = YAML.dump(config, { indent: 2, lineWidth: -1 })
        this.internalYaml = formatted
        if (this.codemirror) {
          this.codemirror.setValue(formatted)
        }
        this.$message.success('格式化成功')
      } catch (error) {
        this.$message.error('YAML 格式错误，无法格式化')
      }
    },

    addVariable() {
      this.$prompt('请输入变量（格式: KEY=VALUE）', '添加变量', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputPattern: /^[A-Z_][A-Z0-9_]*=.+$/,
        inputErrorMessage: '格式错误，请使用 KEY=VALUE 格式，KEY 只能包含大写字母、数字和下划线'
      }).then(({ value }) => {
        const [key, ...valueParts] = value.split('=')
        const variableValue = valueParts.join('=') // 支持值中包含 =
        
        if (this.internalVariables[key]) {
          this.$message.warning('变量已存在')
          return
        }
        this.$set(this.internalVariables, key, variableValue)
        this.$emit('update:variables', this.internalVariables)
      }).catch(() => {})
    },

    deleteVariable(key) {
      this.$confirm(`确认删除变量 ${key}？`, '提示', {
        type: 'warning'
      }).then(() => {
        this.$delete(this.internalVariables, key)
        this.$emit('update:variables', this.internalVariables)
        this.$message.success('删除成功')
      }).catch(() => {})
    },

    getYamlContent() {
      return this.internalYaml
    },

    getVariables() {
      return this.internalVariables
    }
  }
}
</script>

<style scoped lang="scss">
.yaml-editor-container {
  .variables-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .variable-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 15px;
    background-color: #f5f7fa;
    border-radius: 4px;
    border: 1px solid #e4e7ed;

    .variable-code {
      flex: 1;
      font-family: 'Courier New', Consolas, monospace;
      font-size: 14px;
      color: #606266;
      background-color: #fff;
      padding: 5px 10px;
      border-radius: 3px;
      border: 1px solid #dcdfe6;
    }

    .el-button {
      margin-left: 10px;
    }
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
      height: v-bind(height);
      font-size: 14px;
      line-height: 1.6;
    }
  }
}
</style>

