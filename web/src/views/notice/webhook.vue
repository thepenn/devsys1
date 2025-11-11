<template>
  <div class="app-container">
    <el-card shadow="never">
      <div slot="header" class="header">
        <div><i class="el-icon-bell" /> 通用 Webhook</div>
        <div>
          <el-button @click="fetchData" :loading="loading">刷新</el-button>
          <el-button type="primary" icon="el-icon-plus" @click="handleCreate">创建配置</el-button>
        </div>
      </div>

      <el-table v-loading="loading" :data="webhookList" border style="width: 100%">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="名称" min-width="150">
          <template slot-scope="scope">
            <strong>{{ scope.row.name }}</strong>
          </template>
        </el-table-column>
        <el-table-column label="路径" min-width="260">
          <template slot-scope="scope">
            <span class="mono-text">{{ scope.row.path }}</span>
            <el-button type="text" size="mini" icon="el-icon-document-copy" @click="copyPath(scope.row.path)">复制</el-button>
          </template>
        </el-table-column>
        <el-table-column prop="type" label="类型" width="120" />
        <el-table-column label="状态" width="100">
          <template slot-scope="scope">
            <el-tag :type="scope.row.is_active ? 'success' : 'info'" size="small">
              {{ scope.row.is_active ? "启用" : "禁用" }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="trigger_count" label="触发次数" width="100" />
        <el-table-column label="最后触发" width="180">
          <template slot-scope="scope">
            {{ formatTimestamp(scope.row.last_triggered) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template slot-scope="scope">
            <el-button type="text" size="small" icon="el-icon-view" @click="handleView(scope.row)">查看</el-button>
            <el-button type="text" size="small" icon="el-icon-edit" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button type="text" size="small" icon="el-icon-delete" style="color: #f56c6c" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination v-if="total > 0" style="margin-top: 20px; text-align: right" :current-page="page" :page-size="pageSize" :page-sizes="[10, 20, 50, 100]" :total="total" layout="total, sizes, prev, pager, next, jumper"
        @current-change="handlePageChange" @size-change="handleSizeChange" />
    </el-card>

    <!-- 创建/编辑 -->
    <el-dialog :title="dialogTitle" :visible.sync="dialogVisible" width="88%" :close-on-click-modal="false" custom-class="notice-webhook-dialog" @closed="handleDialogClosed">
      <el-form ref="webhookForm" :model="webhookForm" :rules="webhookRules" label-width="120px">
        <el-form-item label="配置名称" prop="name">
          <el-input v-model="webhookForm.name" placeholder="请输入配置名称" />
        </el-form-item>
        <el-form-item label="监听路径" prop="path">
          <el-input v-model="webhookForm.path" placeholder="例如 /api/v1/webhook/apifox" @blur="normalizePath" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="webhookForm.description" type="textarea" :rows="2" placeholder="配置描述" />
        </el-form-item>
        <el-form-item label="类型">
          <el-input v-model="webhookForm.type" placeholder="自定义类型标签，选填" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="webhookForm.is_active" />
        </el-form-item>

        <el-divider>结构定义</el-divider>
        <el-form-item label="JSON Schema" prop="schema" class="schema-json-item">
          <el-input
            v-model="webhookForm.schema"
            type="textarea"
            :rows="18"
            placeholder="请输入符合 JSON Schema 规范的定义"
            class="schema-textarea"
          />
          <div class="schema-actions">
            <el-button type="text" icon="el-icon-magic-stick" @click="formatSchema">格式化</el-button>
          </div>
        </el-form-item>

        <el-divider>示例 Payload</el-divider>
        <el-form-item label-width="0">
          <el-input v-model="webhookForm.sample" type="textarea" :rows="6" placeholder="示例 JSON，便于预览" />
        </el-form-item>
      </el-form>

      <span slot="footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </span>
    </el-dialog>

    <!-- 查看详情 -->
    <el-dialog title="Webhook 配置详情" :visible.sync="viewDialogVisible" width="70%" custom-class="notice-webhook-view-dialog" @closed="handleViewDialogClosed">
      <el-descriptions v-if="currentWebhook" :column="1" border>
        <el-descriptions-item label="名称">{{
          currentWebhook.name
        }}</el-descriptions-item>
        <el-descriptions-item label="监听路径">
          <div class="detail-url-row">
            <span class="mono-text">{{ currentWebhook.path }}</span>
            <el-button type="text" size="mini" icon="el-icon-document-copy" @click="copyPath(currentWebhook.path)">复制</el-button>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="完整地址">
          <div class="detail-url-row">
            <span class="mono-text">{{
              fullWebhookURL(currentWebhook.path)
            }}</span>
            <el-button type="text" size="mini" icon="el-icon-document-copy" @click="copyWebhookURL(currentWebhook.path)">复制</el-button>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="类型">{{
          currentWebhook.type || "-"
        }}</el-descriptions-item>
        <el-descriptions-item label="启用状态">
          <el-tag :type="currentWebhook.is_active ? 'success' : 'info'" size="small">
            {{ currentWebhook.is_active ? "启用" : "禁用" }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="描述">
          {{ currentWebhook.description || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="触发次数">{{
          currentWebhook.trigger_count
        }}</el-descriptions-item>
        <el-descriptions-item label="最后触发">{{
          formatTimestamp(currentWebhook.last_triggered)
        }}</el-descriptions-item>
        <el-descriptions-item label="JSON Schema">
          <pre class="schema-preview">{{ viewSchemaText || '-' }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="示例">
          <pre class="sample-preview">{{ currentWebhook.sample || "-" }}</pre>
        </el-descriptions-item>
      </el-descriptions>
      <span slot="footer">
        <el-button @click="viewDialogVisible = false">关闭</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { getWebhooks, getWebhook, createWebhook, updateWebhook, deleteWebhook } from '@/api/notice/webhook'

const createDefaultForm = () => ({
  id: null,
  name: '',
  path: '/api/v1/webhook/',
  description: '',
  type: '',
  is_active: true,
  schema: '',
  sample: ''
})

export default {
  name: 'NoticeWebhook',
  data() {
    const validatePath = (rule, value, callback) => {
      if (!value) {
        return callback(new Error('请输入监听路径'))
      }
      const path = value.trim()
      const pattern = /^\/[A-Za-z0-9_\-/]*$/
      if (!pattern.test(path)) {
        callback(new Error('路径需以 / 开头，只能包含字母、数字、下划线、连字符和/'))
      } else {
        callback()
      }
    }

    const validateSchema = (rule, value, callback) => {
      const text = (value || '').trim()
      if (!text) {
        return callback(new Error('请输入 JSON Schema 定义'))
      }
      try {
        JSON.parse(text)
        callback()
      } catch (error) {
        callback(new Error(`JSON Schema 无效: ${error.message}`))
      }
    }

    return {
      loading: false,
      webhookList: [],
      total: 0,
      page: 1,
      pageSize: 20,
      dialogVisible: false,
      viewDialogVisible: false,
      submitting: false,
      isEdit: false,
      webhookForm: createDefaultForm(),
      currentWebhook: null,
      viewSchemaText: '',
      webhookRules: {
        name: [{ required: true, message: '请输入配置名称', trigger: 'blur' }],
        path: [{ validator: validatePath, trigger: 'blur' }],
        schema: [{ validator: validateSchema, trigger: 'blur' }]
      },
      baseURL: (typeof window !== 'undefined' && window.location) ? window.location.origin : ''
    }
  },
  computed: {
    dialogTitle() {
      return this.isEdit ? '编辑 Webhook 配置' : '创建 Webhook 配置'
    }
  },
  created() {
    this.fetchData()
  },
  methods: {
    async fetchData() {
      this.loading = true
      try {
        const { items = [], total = 0 } = await getWebhooks({
          page: this.page,
          per_page: this.pageSize
        })

        if (items.length === 0 && total > 0 && this.page > 1) {
          this.page -= 1
          await this.fetchData()
          return
        }

        this.webhookList = items
        this.total = total
      } catch (error) {
        this.handleRequestError('加载 Webhook 列表失败', error)
      } finally {
        this.loading = false
      }
    },

    handlePageChange(page) {
      this.page = page
      this.fetchData()
    },

    handleSizeChange(size) {
      this.pageSize = size
      this.page = 1
      this.fetchData()
    },

    handleRequestError(message, error) {
      let serverMessage = ''
      const data = error?.response?.data
      if (data) {
        if (typeof data === 'string') {
          serverMessage = data
        } else {
          serverMessage = data.message || data.error
        }
      } else if (error?.message) {
        serverMessage = error.message
      }
      this.$message.error(serverMessage || message)
    },

    resetForm() {
      this.webhookForm = createDefaultForm()
      if (this.$refs.webhookForm) {
        this.$refs.webhookForm.resetFields()
      }
    },

    handleDialogClosed() {
      this.isEdit = false
      this.resetForm()
    },

    handleViewDialogClosed() {
      this.currentWebhook = null
      this.viewSchemaText = ''
    },

    handleCreate() {
      this.isEdit = false
      this.resetForm()
      this.dialogVisible = true
    },

    prepareForm(record = {}) {
      return {
        id: record.id || null,
        name: record.name || '',
        path: record.path || '/api/v1/webhook/',
        description: record.description || '',
        type: record.type || '',
        is_active: record.is_active !== undefined ? record.is_active : true,
        schema: this.formatSchemaText(record.schema),
        sample: record.sample || ''
      }
    },

    async handleEdit(row) {
      try {
        const detail = await getWebhook(row.id)
        this.isEdit = true
        this.webhookForm = this.prepareForm(detail)
        this.dialogVisible = true
        this.$nextTick(() => {
          if (this.$refs.webhookForm) {
            this.$refs.webhookForm.clearValidate()
          }
        })
      } catch (error) {
        this.handleRequestError('加载 Webhook 详情失败', error)
      }
    },

    async handleView(row) {
      try {
        const detail = await getWebhook(row.id)
        this.currentWebhook = detail
        this.viewSchemaText = this.formatSchemaText(detail.schema)
        this.viewDialogVisible = true
      } catch (error) {
        this.handleRequestError('加载 Webhook 详情失败', error)
      }
    },

    async handleDelete(row) {
      try {
        await this.$confirm(`确定要删除配置 “${row.name}” 吗？`, '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        await deleteWebhook(row.id)
        this.$message.success('删除成功')
        await this.fetchData()
      } catch (error) {
        if (error !== 'cancel') {
          this.handleRequestError('删除失败', error)
        }
      }
    },

    async handleSubmit() {
      this.$refs.webhookForm.validate(async valid => {
        if (!valid) return

        let normalizedSchema = ''
        try {
          normalizedSchema = this.normalizeSchemaText(this.webhookForm.schema)
        } catch (error) {
          this.$message.error(`JSON Schema 无效: ${error.message}`)
          return
        }

        const payload = {
          name: this.webhookForm.name.trim(),
          path: this.normalizePathValue(this.webhookForm.path),
          description: (this.webhookForm.description || '').trim(),
          type: (this.webhookForm.type || '').trim(),
          is_active: this.webhookForm.is_active,
          schema: normalizedSchema,
          sample: this.webhookForm.sample
        }

        this.submitting = true
        try {
          if (this.isEdit) {
            await updateWebhook(this.webhookForm.id, payload)
            this.$message.success('更新成功')
          } else {
            await createWebhook(payload)
            this.$message.success('创建成功')
          }
          this.dialogVisible = false
          await this.fetchData()
        } catch (error) {
          this.handleRequestError(this.isEdit ? '更新失败' : '创建失败', error)
        } finally {
          this.submitting = false
        }
      })
    },

    formatSchema() {
      try {
        this.webhookForm.schema = this.formatSchemaText(this.webhookForm.schema)
        this.$message.success('格式化完成')
      } catch (error) {
        this.$message.error(`格式化失败: ${error.message}`)
      }
    },

    normalizeSchemaText(text) {
      const source = (text || '').trim()
      if (!source) {
        throw new Error('JSON Schema 不能为空')
      }
      const parsed = JSON.parse(source)
      return JSON.stringify(parsed)
    },

    formatSchemaText(schema) {
      if (!schema) return ''
      let parsed = schema
      if (typeof schema === 'string') {
        try {
          parsed = JSON.parse(schema)
        } catch (error) {
          return schema
        }
      }
      return JSON.stringify(parsed, null, 2)
    },

    formatTimestamp(ts) {
      if (!ts) return '-'
      const date = new Date(ts * 1000)
      return date.toLocaleString('zh-CN', { hour12: false })
    },

    normalizePath() {
      this.webhookForm.path = this.normalizePathValue(this.webhookForm.path)
    },

    normalizePathValue(path) {
      if (!path) return '/'
      let value = path.trim()
      if (!value.startsWith('/')) {
        value = '/' + value
      }
      value = value.replace(/\/+/g, '/')
      return value
    },

    fullWebhookURL(path) {
      const normalized = this.normalizePathValue(path)
      if (!normalized) {
        return ''
      }
      if (!this.baseURL) {
        return normalized
      }
      return `${this.baseURL}${normalized}`
    },

    async copyPath(path) {
      const normalized = this.normalizePathValue(path)
      if (!normalized) {
        this.$message.warning('无效的路径')
        return
      }
      await this.copyText(normalized)
    },

    async copyWebhookURL(path) {
      const url = this.fullWebhookURL(path)
      if (!url) {
        this.$message.warning('无效的地址')
        return
      }
      await this.copyText(url)
    },

    async copyText(text) {
      try {
        if (typeof navigator !== 'undefined' && navigator.clipboard && typeof window !== 'undefined' && window.isSecureContext) {
          await navigator.clipboard.writeText(text)
        } else {
          if (typeof document === 'undefined') {
            throw new Error('clipboard unavailable')
          }
          const textarea = document.createElement('textarea')
          textarea.value = text
          textarea.setAttribute('readonly', '')
          textarea.style.position = 'absolute'
          textarea.style.left = '-9999px'
          document.body.appendChild(textarea)
          textarea.select()
          document.execCommand('copy')
          document.body.removeChild(textarea)
        }
        this.$message.success('已复制到剪贴板')
      } catch (error) {
        this.$message.error('复制失败')
        throw error
      }
    }
  }
}
</script>


<style scoped lang="scss">
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 16px;
  font-weight: bold;
}

.schema-json-item {
  margin-bottom: 20px;
}

.schema-textarea >>> .el-textarea__inner {
  font-family: "Courier New", Courier, monospace;
  min-height: 320px;
}

.schema-actions {
  margin-top: 8px;
  text-align: right;
}

.sample-preview {
  white-space: pre-wrap;
  background: #1f1f1f;
  color: #e8e8e8;
  padding: 10px;
  border-radius: 4px;
  font-family: "Courier New", Courier, monospace;
  font-size: 12px;
}

.schema-preview {
  white-space: pre-wrap;
  background: #f5f7fa;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  padding: 12px;
  font-family: "Courier New", Courier, monospace;
  font-size: 12px;
  max-height: 360px;
  overflow: auto;
}

.mono-text {
  font-family: "Courier New", Courier, monospace;
  word-break: break-all;
}

.detail-url-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

::v-deep .notice-webhook-dialog {
  max-width: 1240px;
  width: 92vw !important;
  top: 2vh;
}

::v-deep .notice-webhook-view-dialog {
  max-width: 960px;
  width: 75vw !important;
  top: 6vh;
}

::v-deep .notice-webhook-dialog .el-dialog__body,
::v-deep .notice-webhook-view-dialog .el-dialog__body {
  max-height: calc(90vh - 160px);
  overflow-y: auto;
  padding-right: 24px;
}
</style>
