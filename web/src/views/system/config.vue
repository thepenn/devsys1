<template>
  <div class="app-container">
    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-input v-model="queryParams.keyword" placeholder="搜索配置键、配置名称或描述" class="filter-item" style="width: 300px;" clearable @keyup.enter.native="getList" />

      <el-select v-model="queryParams.category" placeholder="配置分类" class="filter-item" style="width: 150px;" clearable @change="getList">
        <el-option label="系统配置" value="system" />
        <el-option label="认证配置" value="auth" />
        <el-option label="LDAP配置" value="ldap" />
        <el-option label="OAuth配置" value="oauth" />
        <el-option label="邮件配置" value="email" />
        <el-option label="短信配置" value="sms" />
      </el-select>

      <el-button class="filter-item" type="primary" icon="el-icon-search" @click="getList">
        搜索
      </el-button>

      <el-button v-if="hasPermission('sys_config_set')" class="filter-item" type="primary" icon="el-icon-plus" @click="handleCreate">
        新增配置
      </el-button>
    </div>

    <!-- 配置表格 -->
    <el-table v-loading="loading" :data="configList" style="width: 100%; margin-top: 20px;" stripe border>
      <el-table-column label="配置键" prop="config_key" min-width="150" align="center" />

      <el-table-column label="配置名称" prop="config_name" min-width="120" align="center">
        <template v-slot="scope">
          {{ scope.row.config_name || '未设置' }}
        </template>
      </el-table-column>

      <el-table-column label="配置值" prop="config_value" min-width="200" align="center">
        <template v-slot="scope">
          <span v-if="scope.row.config_type === 'secret'" class="secret-value">
            ********
          </span>
          <span v-else-if="scope.row.config_value && scope.row.config_value.length > 50" :title="scope.row.config_value">
            {{ scope.row.config_value.substring(0, 50) }}...
          </span>
          <span v-else>
            {{ scope.row.config_value || '未设置' }}
          </span>
        </template>
      </el-table-column>

      <el-table-column label="配置类型" min-width="100" align="center">
        <template v-slot="scope">
          <el-tag :type="getConfigTypeTag(scope.row.config_type)" size="small">
            {{ getConfigTypeText(scope.row.config_type) }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="配置分类" min-width="100" align="center">
        <template v-slot="scope">
          <el-tag :type="getCategoryTag(scope.row.category)" size="small">
            {{ getCategoryText(scope.row.category) }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="系统配置" width="80" align="center">
        <template v-slot="scope">
          <el-tag v-if="scope.row.is_system" type="danger" size="mini">是</el-tag>
          <el-tag v-else type="info" size="mini">否</el-tag>
        </template>
      </el-table-column>

      <el-table-column label="公开配置" width="80" align="center">
        <template v-slot="scope">
          <el-tag v-if="scope.row.is_public" type="success" size="mini">是</el-tag>
          <el-tag v-else type="info" size="mini">否</el-tag>
        </template>
      </el-table-column>

      <el-table-column label="描述" prop="description" min-width="150" align="center">
        <template v-slot="scope">
          {{ scope.row.description || '暂无描述' }}
        </template>
      </el-table-column>

      <el-table-column label="操作" width="160" align="center" fixed="right">
        <template v-slot="scope">
          <div style="display: flex; gap: 4px; justify-content: center; flex-wrap: nowrap;">
            <el-button v-if="hasPermission('sys_config_update')" size="mini" type="primary" style="margin: 0; padding: 5px 8px; font-size: 12px;" @click="handleUpdate(scope.row)">
              编辑
            </el-button>
            <el-button v-if="hasPermission('sys_config_delete') && !scope.row.is_system" size="mini" type="danger" style="margin: 0; padding: 5px 8px; font-size: 12px;" @click="handleDelete(scope.row)">
              删除
            </el-button>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <pagination v-show="total>0" :total="total" :page.sync="queryParams.page" :limit.sync="queryParams.perPage" @pagination="getList" />

    <!-- 配置信息对话框 -->
    <el-dialog :title="title" :visible.sync="open" width="1000px" :close-on-click-modal="false" :close-on-press-escape="false">
      <el-form ref="form" :model="form" :rules="dynamicRules" label-width="140px" class="config-form">
        <!-- 选择配置分类 -->
        <div v-if="!form.id" class="form-section">
          <div class="section-title">
            <i class="el-icon-folder"></i>
            选择配置分类
          </div>
          <el-row>
            <el-col :span="24">
              <div class="template-selector">
                <el-radio-group v-model="selectedCategory" @change="handleCategoryChange">
                  <el-radio-button v-for="(template, key) in templates" :key="key" :label="key">
                    <i :class="template.icon"></i>
                    {{ template.name }}
                  </el-radio-button>
                </el-radio-group>
              </div>
            </el-col>
          </el-row>
          <el-row v-if="currentTemplate">
            <el-col :span="24">
              <div class="template-description">
                {{ currentTemplate.description }}
              </div>
            </el-col>
          </el-row>
        </div>

        <!-- 动态配置字段 -->
        <div v-if="currentTemplate" class="form-section">
          <div class="section-title">
            <i :class="currentTemplate.icon"></i>
            {{ currentTemplate.name }}
          </div>

          <el-row :gutter="20">
            <el-col v-for="field in currentTemplate.fields" :key="field.name" :span="getFieldSpan(field.type)">
              <el-form-item :label="field.label" :prop="`config_values.${field.name}`" :rules="getFieldRules(field)">
                <!-- 字符串输入 -->
                <el-input v-if="field.type === 'string'" v-model="form.config_values[field.name]" :placeholder="field.placeholder || `请输入${field.label}`" />

                <!-- 密码输入 -->
                <el-input v-else-if="field.type === 'password'" v-model="form.config_values[field.name]" type="password" show-password :placeholder="field.placeholder || `请输入${field.label}`" />

                <!-- 多行文本 -->
                <el-input v-else-if="field.type === 'textarea'" v-model="form.config_values[field.name]" type="textarea" :rows="4" :placeholder="field.placeholder || `请输入${field.label}`" />

                <!-- 数字输入 -->
                <el-input-number v-else-if="field.type === 'number'" v-model="form.config_values[field.name]" :min="0" style="width: 100%" />

                <!-- 布尔开关 -->
                <el-switch v-else-if="field.type === 'boolean'" v-model="form.config_values[field.name]" active-text="是" inactive-text="否" />

                <!-- 下拉选择 -->
                <el-select v-else-if="field.type === 'select'" v-model="form.config_values[field.name]" style="width: 100%" :placeholder="`请选择${field.label}`">
                  <el-option v-for="option in field.options" :key="option.value" :label="option.label" :value="option.value" />
                </el-select>

                <!-- JSON编辑器 -->
                <el-input v-else-if="field.type === 'json'" v-model="form.config_values[field.name]" type="textarea" :rows="6" placeholder="请输入JSON格式的配置" />

                <!-- 字段描述 -->
                <div v-if="field.description" class="field-description">
                  {{ field.description }}
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <!-- 高级选项 -->
        <div v-if="showAdvanced" class="form-section">
          <div class="section-title">
            <i class="el-icon-s-tools"></i>
            高级选项
          </div>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="系统配置">
                <el-switch v-model="form.is_system" active-text="是" inactive-text="否" />
                <div class="form-tip">系统配置不可删除</div>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="公开配置">
                <el-switch v-model="form.is_public" active-text="是" inactive-text="否" />
                <div class="form-tip">公开配置前端可见</div>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="加密存储">
                <el-switch v-model="form.is_encrypted" active-text="是" inactive-text="否" />
                <div class="form-tip">敏感信息加密存储</div>
              </el-form-item>
            </el-col>
          </el-row>
        </div>
      </el-form>

      <div slot="footer" class="dialog-footer">
        <el-button @click="showAdvanced = !showAdvanced" type="text">
          <i :class="showAdvanced ? 'el-icon-arrow-up' : 'el-icon-arrow-down'"></i>
          {{ showAdvanced ? '隐藏' : '显示' }}高级选项
        </el-button>
        <el-button @click="handleCancel">
          <i class="el-icon-close"></i>
          取消
        </el-button>
        <el-button :loading="loading" type="primary" @click="handleSubmitForm">
          <i class="el-icon-check"></i>
          确定
        </el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { getTemplates, addConfig, deleteConfig, updateConfig, listConfig } from '@/api/system/config'
import { formatTimestamp } from '@/utils/timestamp'
import { mapGetters } from 'vuex'

export default {
  name: 'Config',
  data() {
    return {
      // 遮罩层
      loading: true,
      // 弹出层标题
      title: '',
      // 是否显示弹出层
      open: false,
      // 表单参数
      form: {
        config_values: {}
      },
      // 配置模板
      templates: {},
      // 当前选择的分类
      selectedCategory: 'system',
      // 显示高级选项
      showAdvanced: false,
      // 配置表格数据
      configList: null,
      // 总条数
      total: 0,
      // 查询参数
      queryParams: {
        page: 1,
        perPage: 10,
        keyword: undefined,
        category: undefined
      }
    }
  },
  computed: {
    ...mapGetters(['hasPermission']),
    // 当前模板
    currentTemplate() {
      return this.templates[this.selectedCategory]
    },
    // 动态表单规则
    dynamicRules() {
      const rules = {}
      if (this.currentTemplate && this.currentTemplate.fields) {
        this.currentTemplate.fields.forEach(field => {
          rules[`config_values.${field.name}`] = this.getFieldRules(field)
        })
      }
      return rules
    }
  },
  created() {
    this.loadTemplates()
    this.getList()
  },
  methods: {
    /** 加载配置模板 */
    loadTemplates() {
      getTemplates().then(response => {
        this.templates = response
      })
    },
    /** 查询配置列表 */
    getList() {
      this.loading = true
      listConfig(this.queryParams).then(
        (response) => {
          this.configList = response.items
          this.total = response.total
          this.loading = false
        }
      )
    },
    /** 表单重置 */
    reset() {
      this.form = {
        id: undefined,
        config_key: undefined,
        config_name: undefined,
        config_value: undefined,
        config_type: 'string',
        category: 'system',
        is_system: false,
        is_public: false,
        is_encrypted: false,
        description: undefined,
        default_value: undefined,
        config_values: {}
      }
      this.selectedCategory = 'system'
      this.showAdvanced = false
    },
    /* 处理分类变化 */
    handleCategoryChange(category) {
      this.form.category = category
      this.form.config_values = {}

      // 设置默认值
      if (this.currentTemplate && this.currentTemplate.fields) {
        this.currentTemplate.fields.forEach(field => {
          if (field.default !== undefined) {
            this.$set(this.form.config_values, field.name, field.default)
          }
        })
      }
    },
    /* 获取字段占据的列数 */
    getFieldSpan(fieldType) {
      if (fieldType === 'textarea' || fieldType === 'json') {
        return 24
      }
      return 12
    },
    /* 获取字段验证规则 */
    getFieldRules(field) {
      const rules = []

      if (field.required) {
        rules.push({
          required: true,
          message: `${field.label}不能为空`,
          trigger: field.type === 'select' ? 'change' : 'blur'
        })
      }

      if (field.min_length) {
        rules.push({
          min: field.min_length,
          message: `${field.label}长度不能少于${field.min_length}个字符`,
          trigger: 'blur'
        })
      }

      if (field.max_length) {
        rules.push({
          max: field.max_length,
          message: `${field.label}长度不能超过${field.max_length}个字符`,
          trigger: 'blur'
        })
      }

      if (field.pattern) {
        rules.push({
          pattern: new RegExp(field.pattern),
          message: `${field.label}格式不正确`,
          trigger: 'blur'
        })
      }

      return rules
    },
    /* 处理返回时间的时间戳转化*/
    formatTimestamp(timestamp) {
      return formatTimestamp(timestamp)
    },
    /* 处理配置更新*/
    handleUpdate(row) {
      this.reset()
      this.open = true
      this.title = '修改配置'
      this.form = { ...row }
      this.selectedCategory = row.category

      // 解析配置值
      if (row.config_value) {
        try {
          this.form.config_values = JSON.parse(row.config_value)
        } catch (e) {
          // 如果不是JSON，可能是单个值
          this.form.config_values = { value: row.config_value }
        }
      }
    },
    /* 处理配置删除*/
    handleDelete(row) {
      this.$confirm(
        '是否确认删除配置键为"' + row.config_key + '"的数据项?',
        '警告',
        {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
        .then(() => {
          return deleteConfig(row.config_key)
        })
        .then(() => {
          this.getList()
          this.msgSuccess('删除成功')
        })
        .catch(() => {
          // 错误信息已由拦截器统一处理，这里不需要重复显示
        })
    },
    /* 添加配置*/
    handleCreate() {
      this.reset()
      this.open = true
      this.title = '添加配置'
      this.handleCategoryChange('system')
    },
    /* 处理对话框的提交按钮*/
    handleSubmitForm() {
      this.$refs['form'].validate((valid) => {
        if (valid) {
          // 构建提交数据
          const submitData = {
            config_key: `${this.form.category}_config`,
            config_name: this.currentTemplate.name,
            config_value: JSON.stringify(this.form.config_values),
            config_type: 'json',
            category: this.form.category,
            is_system: this.form.is_system || false,
            is_public: this.form.is_public || false,
            is_encrypted: this.form.is_encrypted || false,
            description: this.currentTemplate.description
          }

          // 如果是编辑模式，保留原有的config_key和id
          if (this.form.id) {
            submitData.id = this.form.id
            submitData.config_key = this.form.config_key
          }

          this.loading = true
          if (this.form.id !== undefined) {
            updateConfig(submitData.config_key, submitData).then(res => {
              this.msgSuccess(`配置更新成功`)
              this.open = false
              this.getList()
            }).finally(() => {
              this.loading = false
            })
          } else {
            addConfig(submitData).then(res => {
              this.msgSuccess(`配置[${res.config_key}]新增成功`)
              this.open = false
              this.getList()
            }).finally(() => {
              this.loading = false
            })
          }
        }
      })
    },
    /* 处理对话框的取消按钮*/
    handleCancel() {
      this.reset()
      this.open = false
    },
    /* 获取配置类型标签 */
    getConfigTypeTag(type) {
      const tagMap = {
        'string': '',
        'int': 'success',
        'bool': 'warning',
        'json': 'primary',
        'secret': 'danger'
      }
      return tagMap[type] || 'info'
    },
    /* 获取配置类型文本 */
    getConfigTypeText(type) {
      const textMap = {
        'string': '字符串',
        'int': '整数',
        'bool': '布尔值',
        'json': 'JSON',
        'secret': '敏感'
      }
      return textMap[type] || '未知'
    },
    /* 获取分类标签 */
    getCategoryTag(category) {
      const tagMap = {
        'system': '',
        'auth': 'success',
        'ldap': 'primary',
        'oauth': 'warning',
        'email': 'danger',
        'sms': 'info'
      }
      return tagMap[category] || 'info'
    },
    /* 获取分类文本 */
    getCategoryText(category) {
      const textMap = {
        'system': '系统',
        'auth': '认证',
        'ldap': 'LDAP',
        'oauth': 'OAuth',
        'email': '邮件',
        'sms': '短信'
      }
      return textMap[category] || '未知'
    }
  }
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
}

.filter-container {
  display: flex;
  align-items: center;
  margin-bottom: 20px;

  .filter-item {
    margin-right: 10px;
  }
}

.secret-value {
  color: #909399;
  font-style: italic;
}

.template-selector {
  margin-bottom: 15px;

  ::v-deep .el-radio-button__inner {
    padding: 12px 20px;

    i {
      margin-right: 5px;
    }
  }
}

.template-description {
  padding: 12px;
  background-color: #f0f9ff;
  border-left: 4px solid #409eff;
  border-radius: 4px;
  color: #606266;
  font-size: 14px;
  line-height: 1.5;
}

.field-description {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.5;
}

.config-form {
  .form-section {
    margin-bottom: 30px;
    padding: 20px;
    background: #f8f9fa;
    border-radius: 8px;
    border-left: 4px solid #409eff;

    .section-title {
      display: flex;
      align-items: center;
      font-size: 16px;
      font-weight: 600;
      color: #303133;
      margin-bottom: 20px;

      i {
        margin-right: 8px;
        color: #409eff;
      }
    }
  }

  .form-tip {
    font-size: 12px;
    color: #909399;
    margin-top: 4px;
  }
}

.dialog-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;

  .el-button {
    margin-left: 10px;
  }
}
</style>