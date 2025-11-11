<template>
  <div class="app-container">
    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-input
        v-model="queryParams.keyword"
        placeholder="搜索项目名称或描述"
        class="filter-item"
        style="width: 300px;"
        clearable
        @keyup.enter.native="getList"
      />
      
      <el-select
        v-model="queryParams.language"
        placeholder="编程语言"
        class="filter-item"
        style="width: 150px;"
        clearable
        @change="getList"
      >
        <el-option label="全部" value="" />
        <el-option label="Golang" value="golang" />
        <el-option label="Java" value="java" />
        <el-option label="Node.js" value="nodejs" />
        <el-option label="Python" value="python" />
      </el-select>

      <el-button 
        class="filter-item" 
        type="primary" 
        icon="el-icon-search" 
        @click="getList"
      >
        搜索
      </el-button>
      
      <el-button 
        v-if="hasPermission('pro_projects_create')"
        class="filter-item" 
        type="primary" 
        icon="el-icon-plus" 
        @click="handleCreate"
      >
        新建项目
      </el-button>
    </div>

    <!-- 项目列表 -->
    <el-table 
      v-loading="loading" 
      :data="projectList" 
      style="width: 100%; margin-top: 20px;"
      stripe
      border
    >
      <el-table-column label="项目名称" width="150" align="left">
        <template v-slot="scope">
          <span style="font-weight: bold; cursor: pointer;" @click="handleDetail(scope.row)">
            {{ scope.row.name }}
          </span>
        </template>
      </el-table-column>

      <el-table-column label="显示名称" width="200" align="left">
        <template v-slot="scope">
          <span style="cursor: pointer;" @click="handleDetail(scope.row)">
            {{ scope.row.display_name || '-' }}
          </span>
        </template>
      </el-table-column>
      
      <el-table-column label="描述" prop="description" min-width="200" align="left" show-overflow-tooltip />
      
      <el-table-column label="语言" width="100" align="center">
        <template v-slot="scope">
          <el-tag size="small" type="info">{{ getLanguageText(scope.row.language) }}</el-tag>
        </template>
      </el-table-column>
      
      <el-table-column label="仓库地址" min-width="200" align="left">
        <template v-slot="scope">
          <a v-if="scope.row.repo_url && scope.row.repo_url.trim()" :href="scope.row.repo_url" target="_blank" style="color: #409EFF;">
            <i class="el-icon-link" /> {{ scope.row.repo_url }}
          </a>
          <span v-else style="color: #909399;">未配置</span>
        </template>
      </el-table-column>

      <el-table-column label="部署次数" width="100" align="center">
        <template v-slot="scope">
          <span style="color: #67C23A; font-weight: bold;">{{ scope.row.deploy_count || 0 }}</span>
        </template>
      </el-table-column>

      <el-table-column label="最后部署" width="160" align="center">
        <template v-slot="scope">
          <div v-if="scope.row.last_deploy_at">
            {{ formatTimestamp(scope.row.last_deploy_at) }}
          </div>
          <span v-else style="color: #909399;">从未部署</span>
        </template>
      </el-table-column>
      
      <el-table-column label="操作" width="250" align="center" fixed="right">
        <template v-slot="scope">
          <el-button type="text" size="small" @click="handleDetail(scope.row)">
            <i class="el-icon-view" /> 详情
          </el-button>
          <el-button 
            v-if="hasPermission('pro_pipelines_list')"
            type="text" 
            size="small" 
            @click="handleTriggerBuild(scope.row)"
          >
            <i class="el-icon-video-play" /> 构建
          </el-button>
          <el-button 
            v-if="hasPermission('pro_projects_update')"
            type="text" 
            size="small" 
            @click="handleEdit(scope.row)"
          >
            <i class="el-icon-edit" /> 编辑
          </el-button>
          <el-button 
            v-if="hasPermission('pro_projects_delete')"
            type="text" 
            size="small" 
            style="color: #F56C6C;" 
            @click="handleDelete(scope.row)"
          >
            <i class="el-icon-delete" /> 删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="pagination-container">
      <el-pagination
        :current-page="queryParams.page"
        :page-sizes="[10, 20, 50, 100]"
        :page-size="queryParams.per_page"
        :total="total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>

    <!-- 创建/编辑项目对话框 -->
    <el-dialog
      :title="dialogTitle"
      :visible.sync="dialogVisible"
      width="600px"
      :close-on-click-modal="false"
    >
      <el-form ref="projectForm" :model="formData" :rules="rules" label-width="120px">
        <el-form-item label="项目名称" prop="name">
          <el-input v-model="formData.name" placeholder="例如: my-app" :disabled="isEdit" />
          <span style="font-size: 12px; color: #909399;">仅允许小写字母、数字和连字符</span>
        </el-form-item>

        <el-form-item label="显示名称" prop="display_name">
          <el-input v-model="formData.display_name" placeholder="例如: 我的应用" />
        </el-form-item>

        <el-form-item label="项目描述" prop="description">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="3"
            placeholder="请输入项目描述"
          />
        </el-form-item>

        <el-form-item label="项目类型" prop="type">
          <el-select v-model="formData.type" placeholder="请选择" style="width: 100%;">
            <el-option label="后端服务" value="backend" />
            <el-option label="前端应用" value="frontend" />
            <el-option label="全栈应用" value="fullstack" />
          </el-select>
        </el-form-item>

        <el-form-item label="编程语言" prop="language">
          <el-select v-model="formData.language" placeholder="请选择" style="width: 100%;">
            <el-option label="Golang" value="golang" />
            <el-option label="Java" value="java" />
            <el-option label="Node.js" value="nodejs" />
            <el-option label="Python" value="python" />
          </el-select>
        </el-form-item>

        <el-form-item label="Git 仓库" prop="repository_url">
          <el-input v-model="formData.repository_url" placeholder="https://github.com/user/repo.git" />
        </el-form-item>

        <el-form-item label="默认分支" prop="repo_branch">
          <el-input v-model="formData.repo_branch" placeholder="main" />
        </el-form-item>

        <el-form-item label="负责人" prop="owner">
          <el-input v-model="formData.owner" placeholder="admin" />
        </el-form-item>
      </el-form>

      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">确定</el-button>
      </div>
    </el-dialog>

    <!-- 触发构建对话框 -->
    <el-dialog
      title="触发构建"
      :visible.sync="buildDialogVisible"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form ref="buildForm" :model="buildFormData" label-width="100px">
        <el-form-item label="项目">
          <el-input :value="selectedProject ? selectedProject.display_name : ''" disabled />
        </el-form-item>

        <el-form-item label="分支" prop="branch">
          <el-input v-model="buildFormData.branch" placeholder="main" />
        </el-form-item>

        <el-form-item label="Commit ID">
          <el-input v-model="buildFormData.commit_id" placeholder="留空则使用最新提交" />
        </el-form-item>
      </el-form>

      <div slot="footer" class="dialog-footer">
        <el-button @click="buildDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitBuild" :loading="buildLoading">
          <i class="el-icon-video-play" /> 开始构建
        </el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { getProjects, createProject, updateProject, deleteProject } from '@/api/project/project'
import { triggerBuild } from '@/api/project/pipeline'

export default {
  name: 'ProjectList',
  computed: {
    ...mapGetters(['hasPermission'])
  },
  data() {
    return {
      loading: false,
      projectList: [],
      total: 0,
      queryParams: {
        keyword: '',
        language: '',
        page: 1,
        per_page: 20
      },
      dialogVisible: false,
      dialogTitle: '新建项目',
      isEdit: false,
      formData: {
        name: '',
        display_name: '',
        description: '',
        type: 'backend',
        language: 'golang',
        repository_url: '',
        repo_branch: 'main',
        owner: ''
      },
      rules: {
        name: [
          { required: true, message: '请输入项目名称', trigger: 'blur' },
          { pattern: /^[a-z0-9-]+$/, message: '仅允许小写字母、数字和连字符', trigger: 'blur' }
        ],
        display_name: [
          { required: true, message: '请输入显示名称', trigger: 'blur' }
        ],
        type: [
          { required: true, message: '请选择项目类型', trigger: 'change' }
        ],
        language: [
          { required: true, message: '请选择编程语言', trigger: 'change' }
        ]
      },
      buildDialogVisible: false,
      buildFormData: {
        branch: 'main',
        commit_id: ''
      },
      selectedProject: null,
      buildLoading: false
    }
  },
  created() {
    this.getList()
  },
  methods: {
    async getList() {
      this.loading = true
      try {
        const data = await getProjects(this.queryParams)
        // 后端返回格式: { projects: { total, items }, pipelines: [] }
        if (data.projects) {
          this.projectList = data.projects.items || []
          this.total = data.projects.total || 0
        } else {
          // 兼容直接返回 { total, items } 的格式
          this.projectList = data.items || []
          this.total = data.total || 0
        }
      } catch (error) {
        console.error(error)
        this.$message.error('获取项目列表失败')
      } finally {
        this.loading = false
      }
    },
    
    handleCreate() {
      this.dialogTitle = '新建项目'
      this.isEdit = false
      this.formData = {
        name: '',
        display_name: '',
        description: '',
        type: 'backend',
        language: 'golang',
        repository_url: '',
        repo_branch: 'main',
        owner: ''
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.projectForm && this.$refs.projectForm.clearValidate()
      })
    },
    
    handleEdit(row) {
      this.dialogTitle = '编辑项目'
      this.isEdit = true
      // 映射后端字段到表单字段
      this.formData = {
        ...row,
        repository_url: row.repo_url || '',
        owner: row.owner_name || ''
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.projectForm && this.$refs.projectForm.clearValidate()
      })
    },
    
    submitForm() {
      this.$refs.projectForm.validate(async(valid) => {
        if (!valid) return
        
        try {
          // 准备提交数据，将 repository_url 映射为 repo_url
          const submitData = {
            ...this.formData,
            repo_url: this.formData.repository_url
          }
          delete submitData.repository_url
          
          if (this.isEdit) {
            await updateProject(submitData.id, submitData)
            this.$message.success('项目更新成功')
          } else {
            await createProject(submitData)
            this.$message.success('项目创建成功')
          }
          this.dialogVisible = false
          this.getList()
        } catch (error) {
          this.$message.error(this.isEdit ? '项目更新失败' : '项目创建失败')
        }
      })
    },
    
    handleDelete(row) {
      this.$confirm(`确认删除项目 "${row.display_name || row.name}" 吗？`, '警告', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async() => {
        try {
          await deleteProject(row.id)
          this.$message.success('删除成功')
          this.getList()
        } catch (error) {
          this.$message.error('删除失败')
        }
      }).catch(() => {})
    },
    
    handleDetail(row) {
      this.$router.push({ path: `/project/${row.id}` })
    },
    
    handleTriggerBuild(row) {
      this.selectedProject = row
      this.buildFormData = {
        branch: row.repo_branch || 'main',
        commit_id: ''
      }
      this.buildDialogVisible = true
    },
    
    async submitBuild() {
      if (!this.selectedProject) return
      
      this.buildLoading = true
      try {
        const params = {
          project_id: this.selectedProject.id,
          branch: this.buildFormData.branch
        }
        if (this.buildFormData.commit_id) {
          params.commit_id = this.buildFormData.commit_id
        }
        
        const response = await triggerBuild(params)
        this.$message.success(`构建已触发，Build #${response.build_number}`)
        this.buildDialogVisible = false
        
        // 跳转到构建详情页
        this.$router.push({ path: `/project/${this.selectedProject.id}/build/${response.id}` })
      } catch (error) {
        this.$message.error('触发构建失败')
      } finally {
        this.buildLoading = false
      }
    },
    
    handleSizeChange(val) {
      this.queryParams.per_page = val
      this.getList()
    },
    
    handleCurrentChange(val) {
      this.queryParams.page = val
      this.getList()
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
    
    formatTimestamp(timestamp) {
      if (!timestamp) return ''
      const date = new Date(timestamp * 1000)
      return date.toLocaleString('zh-CN')
    }
  }
}
</script>

<style scoped>
.filter-item {
  margin-right: 10px;
  margin-bottom: 10px;
}

.pagination-container {
  margin-top: 20px;
  text-align: right;
}

.no-roles {
  color: #909399;
  font-style: italic;
}
</style>

