<template>
  <div class="app-container">
    <el-card shadow="never">
      <div slot="header" class="header">
        <span><i class="el-icon-key" /> 凭证管理</span>
        <el-button 
          type="primary" 
          icon="el-icon-plus"
          @click="handleCreate"
        >
          创建凭证
        </el-button>
      </div>

      <!-- 凭证列表 -->
      <el-table
        v-loading="loading"
        :data="credentials"
        border
        style="width: 100%"
      >
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="凭证名称" min-width="150">
          <template slot-scope="scope">
            <i :class="getCredentialIcon(scope.row.type)" />
            {{ scope.row.name }}
          </template>
        </el-table-column>
        <el-table-column label="凭证类型" width="150">
          <template slot-scope="scope">
            <el-tag :type="getCredentialTypeTag(scope.row.type)">
              {{ getCredentialTypeName(scope.row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="详细信息" min-width="250">
          <template slot-scope="scope">
            <!-- Git 凭证 -->
            <div v-if="scope.row.type === 'git'">
              <div>
                <strong>认证方式:</strong>
                <span v-if="scope.row.git_auth_type === 'http'">HTTP (用户名密码)</span>
                <span v-else-if="scope.row.git_auth_type === 'token'">Token</span>
                <span v-else>SSH 密钥</span>
              </div>
              <div v-if="scope.row.git_auth_type !== 'ssh'">
                <strong>用户名:</strong> {{ scope.row.git_username }}
              </div>
            </div>
            <!-- Docker 凭证 -->
            <div v-if="scope.row.type === 'docker'">
              <div><strong>Registry:</strong> {{ scope.row.docker_registry }}</div>
              <div><strong>用户名:</strong> {{ scope.row.docker_username }}</div>
            </div>
            <!-- Kubernetes 凭证 -->
            <div v-if="scope.row.type === 'kubernetes'">
              <div><strong>API Server:</strong> {{ scope.row.k8s_server }}</div>
              <div><strong>认证方式:</strong> {{ scope.row.k8s_auth_type === 'token' ? 'Token' : 'KubeConfig' }}</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template slot-scope="scope">
            <el-tag :type="scope.row.is_active ? 'success' : 'info'" size="small">
              {{ scope.row.is_active ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template slot-scope="scope">
            {{ formatTimestamp(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template slot-scope="scope">
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-view"
              @click="handleView(scope.row)"
            >
              查看
            </el-button>
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-edit"
              @click="handleEdit(scope.row)"
            >
              编辑
            </el-button>
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-delete"
              style="color: #F56C6C;"
              @click="handleDelete(scope.row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <el-pagination
        v-if="total > 0"
        style="margin-top: 20px; text-align: right;"
        :current-page="page"
        :page-sizes="[10, 20, 50, 100]"
        :page-size="pageSize"
        :total="total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
      />
    </el-card>

    <!-- 创建/编辑凭证对话框 -->
    <el-dialog
      :title="dialogTitle"
      :visible.sync="dialogVisible"
      width="800px"
      :close-on-click-modal="false"
    >
      <el-form 
        ref="credentialForm" 
        :model="credentialForm" 
        :rules="credentialRules"
        label-width="120px"
      >
        <el-form-item label="凭证名称" prop="name">
          <el-input 
            v-model="credentialForm.name" 
            placeholder="请输入凭证名称，用于在 Pipeline 中引用"
          />
        </el-form-item>

        <el-form-item label="凭证类型" prop="type">
          <el-radio-group v-model="credentialForm.type" :disabled="isEdit">
            <el-radio label="git">Git 仓库</el-radio>
            <el-radio label="docker">Docker Registry</el-radio>
            <el-radio label="kubernetes">Kubernetes</el-radio>
          </el-radio-group>
        </el-form-item>

        <!-- Git 凭证表单 -->
        <template v-if="credentialForm.type === 'git'">
          <el-form-item label="认证方式" prop="git_auth_type">
          <el-radio-group v-model="credentialForm.git_auth_type">
            <el-radio label="http">HTTP (用户名密码)</el-radio>
            <el-radio label="token">Token (Personal Access Token)</el-radio>
            <el-radio label="ssh">SSH 密钥</el-radio>
          </el-radio-group>
        </el-form-item>

        <template v-if="credentialForm.git_auth_type === 'http'">
          <el-form-item label="用户名" prop="git_username">
            <el-input v-model="credentialForm.git_username" placeholder="Git 用户名" />
          </el-form-item>
          <el-form-item label="密码" prop="git_password">
            <el-input 
              v-model="credentialForm.git_password" 
              type="password" 
              placeholder="Git 密码或 Personal Access Token"
              show-password
            />
          </el-form-item>
        </template>

        <template v-if="credentialForm.git_auth_type === 'token'">
          <el-form-item label="用户名" prop="git_username">
            <el-input v-model="credentialForm.git_username" placeholder="Git 用户名（例如 GitHub 用户名）" />
          </el-form-item>
          <el-form-item label="Access Token" prop="git_token">
            <el-input 
              v-model="credentialForm.git_token" 
              type="password" 
              placeholder="Personal Access Token"
              show-password
            />
          </el-form-item>
        </template>

        <template v-if="credentialForm.git_auth_type === 'ssh'">
          <el-form-item label="SSH 私钥" prop="git_ssh_private_key">
            <el-input 
              v-model="credentialForm.git_ssh_private_key" 
                type="textarea" 
                :rows="10"
                placeholder="-----BEGIN OPENSSH PRIVATE KEY-----&#10;...&#10;-----END OPENSSH PRIVATE KEY-----"
              />
            </el-form-item>
          </template>
        </template>

        <!-- Docker 凭证表单 -->
        <template v-if="credentialForm.type === 'docker'">
          <el-form-item label="Registry 地址" prop="docker_registry">
            <el-input 
              v-model="credentialForm.docker_registry" 
              placeholder="例如: registry.cn-hangzhou.aliyuncs.com"
            />
          </el-form-item>
          <el-form-item label="用户名" prop="docker_username">
            <el-input v-model="credentialForm.docker_username" placeholder="Docker 用户名" />
          </el-form-item>
          <el-form-item label="密码" prop="docker_password">
            <el-input 
              v-model="credentialForm.docker_password" 
              type="password" 
              placeholder="Docker 密码"
              show-password
            />
          </el-form-item>
        </template>

        <!-- Kubernetes 凭证表单 -->
        <template v-if="credentialForm.type === 'kubernetes'">
          <el-form-item label="API Server" prop="k8s_server">
            <el-input 
              v-model="credentialForm.k8s_server" 
              placeholder="例如: https://kubernetes.default.svc"
            />
          </el-form-item>
          <el-form-item label="认证方式" prop="k8s_auth_type">
            <el-radio-group v-model="credentialForm.k8s_auth_type">
              <el-radio label="token">Token</el-radio>
              <el-radio label="kubeconfig">KubeConfig</el-radio>
            </el-radio-group>
          </el-form-item>

          <template v-if="credentialForm.k8s_auth_type === 'token'">
            <el-form-item label="Token" prop="k8s_token">
              <el-input 
                v-model="credentialForm.k8s_token" 
                type="textarea" 
                :rows="5"
                placeholder="Kubernetes Service Account Token"
              />
            </el-form-item>
          </template>

          <template v-if="credentialForm.k8s_auth_type === 'kubeconfig'">
            <el-form-item label="KubeConfig" prop="k8s_kubeconfig">
              <el-input 
                v-model="credentialForm.k8s_kubeconfig" 
                type="textarea" 
                :rows="10"
                placeholder="apiVersion: v1&#10;kind: Config&#10;..."
              />
            </el-form-item>
          </template>
        </template>

        <el-form-item label="状态">
          <el-switch v-model="credentialForm.is_active" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>

      <span slot="footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">
          {{ isEdit ? '更新' : '创建' }}
        </el-button>
      </span>
    </el-dialog>

    <!-- 查看凭证详情对话框 -->
    <el-dialog
      title="凭证详情"
      :visible.sync="viewDialogVisible"
      width="800px"
    >
      <el-descriptions v-if="viewCredential" :column="2" border>
        <el-descriptions-item label="凭证名称" :span="2">
          {{ viewCredential.name }}
        </el-descriptions-item>
        <el-descriptions-item label="凭证类型">
          <el-tag :type="getCredentialTypeTag(viewCredential.type)">
            {{ getCredentialTypeName(viewCredential.type) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="viewCredential.is_active ? 'success' : 'info'">
            {{ viewCredential.is_active ? '启用' : '禁用' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">
          {{ formatTimestamp(viewCredential.created_at) }}
        </el-descriptions-item>
        <el-descriptions-item label="更新时间">
          {{ formatTimestamp(viewCredential.updated_at) }}
        </el-descriptions-item>
      </el-descriptions>

      <!-- Git 凭证详情 -->
      <div v-if="viewCredential && viewCredential.type === 'git'" class="credential-detail">
        <h4><i class="el-icon-connection" /> Git 凭证信息</h4>
        <el-descriptions :column="1" border>
          <el-descriptions-item label="认证方式">
            <span v-if="viewCredential.git_auth_type === 'http'">HTTP (用户名密码)</span>
            <span v-else-if="viewCredential.git_auth_type === 'token'">Token (Personal Access Token)</span>
            <span v-else>SSH 密钥</span>
          </el-descriptions-item>
          <el-descriptions-item v-if="viewCredential.git_auth_type !== 'ssh'" label="用户名">
            {{ viewCredential.git_username || '-' }}
          </el-descriptions-item>
          <el-descriptions-item v-if="viewCredential.git_auth_type === 'http'" label="密码">
            <span style="font-family: monospace;">******</span>
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-view"
              @click="showPassword = !showPassword"
            >
              {{ showPassword ? '隐藏' : '显示' }}
            </el-button>
            <span v-if="showPassword" style="margin-left: 10px; color: #F56C6C;">
              {{ viewCredential.git_password }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item v-if="viewCredential.git_auth_type === 'token'" label="Access Token">
            <span style="font-family: monospace;">******</span>
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-view"
              @click="showGitToken = !showGitToken"
            >
              {{ showGitToken ? '隐藏' : '显示' }}
            </el-button>
            <span v-if="showGitToken" style="margin-left: 10px; color: #F56C6C;">
              {{ viewCredential.git_token }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item v-if="viewCredential.git_auth_type === 'ssh'" label="SSH 私钥">
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-view"
              @click="showSSHKey = !showSSHKey"
            >
              {{ showSSHKey ? '隐藏' : '显示' }}
            </el-button>
            <pre v-if="showSSHKey" class="ssh-key-display">{{ viewCredential.git_ssh_private_key }}</pre>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <!-- Docker 凭证详情 -->
      <div v-if="viewCredential && viewCredential.type === 'docker'" class="credential-detail">
        <h4><i class="el-icon-box" /> Docker Registry 凭证</h4>
        <el-descriptions :column="1" border>
          <el-descriptions-item label="Registry 地址">
            {{ viewCredential.docker_registry || '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="用户名">
            {{ viewCredential.docker_username || '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="密码">
            <span style="font-family: monospace;">******</span>
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-view"
              @click="showDockerPassword = !showDockerPassword"
            >
              {{ showDockerPassword ? '隐藏' : '显示' }}
            </el-button>
            <span v-if="showDockerPassword" style="margin-left: 10px; color: #F56C6C;">
              {{ viewCredential.docker_password }}
            </span>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <!-- Kubernetes 凭证详情 -->
      <div v-if="viewCredential && viewCredential.type === 'kubernetes'" class="credential-detail">
        <h4><i class="el-icon-coordinate" /> Kubernetes 凭证</h4>
        <el-descriptions :column="1" border>
          <el-descriptions-item label="API Server">
            {{ viewCredential.k8s_server || '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="认证方式">
            {{ viewCredential.k8s_auth_type === 'token' ? 'Token' : 'KubeConfig' }}
          </el-descriptions-item>
          <el-descriptions-item v-if="viewCredential.k8s_auth_type === 'token'" label="Token">
            <span style="font-family: monospace;">******</span>
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-view"
              @click="showK8sToken = !showK8sToken"
            >
              {{ showK8sToken ? '隐藏' : '显示' }}
            </el-button>
            <pre v-if="showK8sToken" class="token-display">{{ viewCredential.k8s_token }}</pre>
          </el-descriptions-item>
          <el-descriptions-item v-if="viewCredential.k8s_auth_type === 'kubeconfig'" label="KubeConfig">
            <el-button 
              type="text" 
              size="small" 
              icon="el-icon-view"
              @click="showKubeConfig = !showKubeConfig"
            >
              {{ showKubeConfig ? '隐藏' : '显示' }}
            </el-button>
            <pre v-if="showKubeConfig" class="kubeconfig-display">{{ viewCredential.k8s_kubeconfig }}</pre>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <span slot="footer">
        <el-button @click="viewDialogVisible = false">关闭</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { getCredentialList, createCredential, updateCredential, deleteCredential } from '@/api/project/credential'

export default {
  name: 'CredentialManagement',
  data() {
    const validateGitUsername = (rule, value, callback) => {
      if (this.credentialForm.type === 'git' && ['http', 'token'].includes(this.credentialForm.git_auth_type)) {
        if (!value) {
          return callback(new Error('请输入用户名'))
        }
      }
      callback()
    }

    const validateGitPassword = (rule, value, callback) => {
      if (this.credentialForm.type === 'git' && this.credentialForm.git_auth_type === 'http') {
        if (!value) {
          return callback(new Error('请输入密码'))
        }
      }
      callback()
    }

    const validateGitToken = (rule, value, callback) => {
      if (this.credentialForm.type === 'git' && this.credentialForm.git_auth_type === 'token') {
        if (!value) {
          return callback(new Error('请输入 Access Token'))
        }
      }
      callback()
    }

    const validateGitSSHKey = (rule, value, callback) => {
      if (this.credentialForm.type === 'git' && this.credentialForm.git_auth_type === 'ssh') {
        if (!value) {
          return callback(new Error('请输入 SSH 私钥'))
        }
      }
      callback()
    }

    return {
      loading: false,
      credentials: [],
      total: 0,
      page: 1,
      pageSize: 20,
      dialogVisible: false,
      viewDialogVisible: false,
      isEdit: false,
      submitting: false,
      viewCredential: null,
      showPassword: false,
      showGitToken: false,
      showSSHKey: false,
      showDockerPassword: false,
      showK8sToken: false,
      showKubeConfig: false,
      credentialForm: {
        name: '',
        type: 'git',
        git_auth_type: 'http',
        git_username: '',
        git_password: '',
        git_token: '',
        git_ssh_private_key: '',
        docker_registry: '',
        docker_username: '',
        docker_password: '',
        k8s_server: '',
        k8s_auth_type: 'token',
        k8s_token: '',
        k8s_kubeconfig: '',
        is_active: true
      },
      credentialRules: {
        name: [{ required: true, message: '请输入凭证名称', trigger: 'blur' }],
        type: [{ required: true, message: '请选择凭证类型', trigger: 'change' }],
        git_auth_type: [{ required: true, message: '请选择认证方式', trigger: 'change' }],
        git_username: [{ validator: validateGitUsername, trigger: 'blur' }],
        git_password: [{ validator: validateGitPassword, trigger: 'blur' }],
        git_token: [{ validator: validateGitToken, trigger: 'blur' }],
        git_ssh_private_key: [{ validator: validateGitSSHKey, trigger: 'blur' }],
        docker_registry: [{ required: true, message: '请输入 Registry 地址', trigger: 'blur' }],
        docker_username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
        docker_password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
        k8s_server: [{ required: true, message: '请输入 API Server 地址', trigger: 'blur' }],
        k8s_auth_type: [{ required: true, message: '请选择认证方式', trigger: 'change' }],
        k8s_token: [{ required: true, message: '请输入 Token', trigger: 'blur' }],
        k8s_kubeconfig: [{ required: true, message: '请输入 KubeConfig', trigger: 'blur' }]
      }
    }
  },
  computed: {
    dialogTitle() {
      return this.isEdit ? '编辑凭证' : '创建凭证'
    }
  },
  created() {
    this.loadCredentials()
  },
  watch: {
    'credentialForm.type'() {
      if (this.$refs.credentialForm) {
        this.$nextTick(() => {
          this.$refs.credentialForm.clearValidate()
        })
      }
    },
    'credentialForm.git_auth_type'() {
      if (this.$refs.credentialForm) {
        this.$nextTick(() => {
          this.$refs.credentialForm.clearValidate(['git_username', 'git_password', 'git_token', 'git_ssh_private_key'])
        })
      }
    }
  },
  methods: {
    async loadCredentials() {
      this.loading = true
      try {
        const response = await getCredentialList({
          page: this.page,
          page_size: this.pageSize
        })
        this.credentials = response.data || []
        this.total = response.total || 0
      } catch (error) {
        this.$message.error('加载凭证列表失败')
      } finally {
        this.loading = false
      }
    },

    handleCreate() {
      this.isEdit = false
      this.resetForm()
      this.dialogVisible = true
    },

    handleView(row) {
      this.viewCredential = row
      this.showPassword = false
      this.showGitToken = false
      this.showSSHKey = false
      this.showDockerPassword = false
      this.showK8sToken = false
      this.showKubeConfig = false
      this.viewDialogVisible = true
    },

    handleEdit(row) {
      this.isEdit = true
      this.credentialForm = { ...row }
      if (this.credentialForm.git_auth_type === 'http') {
        this.credentialForm.git_password = ''
      } else if (this.credentialForm.git_auth_type === 'token') {
        this.credentialForm.git_token = ''
      } else if (this.credentialForm.git_auth_type === 'ssh') {
        this.credentialForm.git_ssh_private_key = ''
      }
      this.dialogVisible = true
    },

    async handleSubmit() {
      this.$refs.credentialForm.validate(async(valid) => {
        if (!valid) return

        this.submitting = true
        try {
          // 根据凭证类型，只提交相关字段
          const payload = await this.buildCredentialPayload()
          
          if (this.isEdit) {
            await updateCredential(this.credentialForm.id, payload)
            this.$message.success('凭证更新成功')
          } else {
            await createCredential(payload)
            this.$message.success('凭证创建成功')
          }

          this.dialogVisible = false
          this.loadCredentials()
        } catch (error) {
          this.$message.error(this.isEdit ? '凭证更新失败' : '凭证创建失败')
        } finally {
          this.submitting = false
        }
      })
    },

    // 根据凭证类型构建提交的数据（只包含相关字段）
    async buildCredentialPayload() {
      // 导入 RSA 加密函数
      const { encryptUserPassword } = await import('@/utils/rsa')
      
      const basePayload = {
        name: this.credentialForm.name,
        type: this.credentialForm.type,
        is_active: this.credentialForm.is_active
      }

      // 如果是编辑模式，添加 ID
      if (this.isEdit) {
        basePayload.id = this.credentialForm.id
      }

      // 根据凭证类型添加相关字段，并对敏感字段进行 RSA 加密
      switch (this.credentialForm.type) {
        case 'git':
          basePayload.git_auth_type = this.credentialForm.git_auth_type
          if (this.credentialForm.git_auth_type === 'http') {
            basePayload.git_username = this.credentialForm.git_username
            // RSA 加密密码
            if (this.credentialForm.git_password) {
              basePayload.git_password = await encryptUserPassword(this.credentialForm.git_password)
            }
          } else if (this.credentialForm.git_auth_type === 'token') {
            basePayload.git_username = this.credentialForm.git_username
            if (this.credentialForm.git_token) {
              basePayload.git_token = await encryptUserPassword(this.credentialForm.git_token)
            }
          } else if (this.credentialForm.git_auth_type === 'ssh') {
            // RSA 加密 SSH 私钥
            if (this.credentialForm.git_ssh_private_key) {
              basePayload.git_ssh_private_key = await encryptUserPassword(this.credentialForm.git_ssh_private_key)
            }
          }
          break

        case 'docker':
          basePayload.docker_registry = this.credentialForm.docker_registry
          basePayload.docker_username = this.credentialForm.docker_username
          // RSA 加密密码
          if (this.credentialForm.docker_password) {
            basePayload.docker_password = await encryptUserPassword(this.credentialForm.docker_password)
          }
          break

        case 'kubernetes':
          basePayload.k8s_server = this.credentialForm.k8s_server
          basePayload.k8s_auth_type = this.credentialForm.k8s_auth_type
          if (this.credentialForm.k8s_auth_type === 'token') {
            // RSA 加密 Token
            if (this.credentialForm.k8s_token) {
              basePayload.k8s_token = await encryptUserPassword(this.credentialForm.k8s_token)
            }
          } else if (this.credentialForm.k8s_auth_type === 'kubeconfig') {
            // RSA 加密 Kubeconfig
            if (this.credentialForm.k8s_kubeconfig) {
              basePayload.k8s_kubeconfig = await encryptUserPassword(this.credentialForm.k8s_kubeconfig)
            }
          }
          break
      }

      return basePayload
    },

    async handleDelete(row) {
      try {
        await this.$confirm(`确定要删除凭证 "${row.name}" 吗？删除后将无法恢复！`, '警告', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })

        await deleteCredential(row.id)
        this.$message.success('凭证删除成功')
        this.loadCredentials()
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('凭证删除失败')
        }
      }
    },

    handleSizeChange(val) {
      this.pageSize = val
      this.page = 1
      this.loadCredentials()
    },

    handlePageChange(val) {
      this.page = val
      this.loadCredentials()
    },

    resetForm() {
      this.credentialForm = {
        name: '',
        type: 'git',
        git_auth_type: 'http',
        git_username: '',
        git_password: '',
        git_token: '',
        git_ssh_private_key: '',
        docker_registry: '',
        docker_username: '',
        docker_password: '',
        k8s_server: '',
        k8s_auth_type: 'token',
        k8s_token: '',
        k8s_kubeconfig: '',
        is_active: true
      }
      if (this.$refs.credentialForm) {
        this.$refs.credentialForm.clearValidate()
      }
    },

    getCredentialIcon(type) {
      const icons = {
        git: 'el-icon-connection',
        docker: 'el-icon-box',
        kubernetes: 'el-icon-coordinate'
      }
      return icons[type] || 'el-icon-key'
    },

    getCredentialTypeName(type) {
      const names = {
        git: 'Git 仓库',
        docker: 'Docker Registry',
        kubernetes: 'Kubernetes'
      }
      return names[type] || type
    },

    getCredentialTypeTag(type) {
      const tags = {
        git: 'primary',
        docker: 'success',
        kubernetes: 'warning'
      }
      return tags[type] || 'info'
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
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  
  span {
    font-size: 16px;
    font-weight: 500;
    
    i {
      margin-right: 8px;
    }
  }
}

.credential-detail {
  margin-top: 20px;
  
  h4 {
    margin-bottom: 15px;
    color: #303133;
    font-size: 16px;
    
    i {
      margin-right: 8px;
    }
  }
}

.ssh-key-display,
.token-display,
.kubeconfig-display {
  margin-top: 10px;
  padding: 12px;
  background-color: #f5f7fa;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-family: 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.6;
  max-height: 300px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
