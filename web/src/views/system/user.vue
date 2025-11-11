<template>
  <div class="app-container">
    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-input v-model="queryParams.keyword" placeholder="搜索用户名、昵称、邮箱或手机号" class="filter-item" style="width: 300px;" clearable @keyup.enter.native="getList" />

      <el-button class="filter-item" type="primary" icon="el-icon-search" @click="getList">
        搜索
      </el-button>

      <el-button v-if="hasPermission('sys_users_create')" class="filter-item" type="primary" icon="el-icon-plus" @click="handleCreate">
        新增用户
      </el-button>

    </div>

    <!-- 用户表格 -->
    <el-table v-loading="loading" :data="userList" style="width: 100%; margin-top: 20px;" @selection-change="handleSelectionChange" stripe border>
      <el-table-column type="selection" width="55" align="center" :selectable="isUsernameAdmin" />

      <el-table-column label="用户名" prop="username" min-width="100" align="center" />

      <el-table-column label="昵称" prop="nickname" min-width="100" align="center">
        <template v-slot="scope">
          {{ scope.row.nickname || '未设置' }}
        </template>
      </el-table-column>

      <el-table-column label="邮箱" prop="email" min-width="150" align="center">
        <template v-slot="scope">
          {{ scope.row.email || '未设置' }}
        </template>
      </el-table-column>

      <el-table-column label="手机号" prop="phone" min-width="120" align="center">
        <template v-slot="scope">
          {{ scope.row.phone || '未设置' }}
        </template>
      </el-table-column>

      <el-table-column label="用户来源" min-width="100" align="center">
        <template v-slot="scope">
          <el-tag :type="getUserSourceType(scope.row.user_source)" size="small">
            {{ getUserSourceText(scope.row.user_source) }}
          </el-tag>
        </template>
      </el-table-column>

      <el-table-column label="角色" min-width="120" align="center">
        <template v-slot="scope">
          <span v-if="scope.row.roles && scope.row.roles.length > 0">
            {{ getRoleNames(scope.row.roles) }}
          </span>
          <span v-else class="no-roles">暂无角色</span>
        </template>
      </el-table-column>

      <el-table-column label="状态" width="80" align="center">
        <template v-slot="scope">
          <el-switch v-model="scope.row.status" @change="handleStatusChange(scope.row)" :disabled="scope.row.username === 'admin'" />
        </template>
      </el-table-column>

      <el-table-column label="最后登录" min-width="150" align="center">
        <template v-slot="scope">
          <div v-if="scope.row.last_login_at">
            {{ formatTimestamp(scope.row.last_login_at) }}
          </div>
          <span v-else class="no-login">从未登录</span>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="160" align="center" fixed="right">
        <template v-slot="scope">
          <div style="display: flex; gap: 4px; justify-content: center; flex-wrap: nowrap;">
            <el-button v-if="hasPermission('sys_users_update')" size="mini" type="primary" style="margin: 0; padding: 5px 8px; font-size: 12px;" @click="handleUpdate(scope.row)">
              编辑
            </el-button>
            <el-button v-if="hasPermission('sys_users_update')" size="mini" type="warning" style="margin: 0; padding: 5px 8px; font-size: 12px;" @click="handleResetPwd(scope.row)">
              重置
            </el-button>
            <el-button v-if="hasPermission('sys_users_delete') " size="mini" type="danger" style="margin: 0; padding: 5px 8px; font-size: 12px;" @click="handleDelete(scope.row)">
              删除
            </el-button>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <pagination v-show="total>0" :total="total" :page.sync="queryParams.page" :limit.sync="queryParams.perPage" @pagination="getList" />
    <!-- 用户信息对话框 -->
    <el-dialog :title="title" :visible.sync="open" width="900px" :close-on-click-modal="false" :close-on-press-escape="false">
      <el-form ref="form" :model="form" :rules="rules" label-width="100px" class="user-form">
        <!-- 基本信息 -->
        <div class="form-section">
          <div class="section-title">
            <i class="el-icon-user"></i>
            基本信息
          </div>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="用户名" prop="username">
                <el-input v-model="form.username" :disabled="form.id !== undefined" placeholder="请输入用户名" prefix-icon="el-icon-user" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="昵称" prop="nickname">
                <el-input v-model="form.nickname" placeholder="请输入用户昵称" prefix-icon="el-icon-s-custom" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <!-- 联系信息 -->
        <div class="form-section">
          <div class="section-title">
            <i class="el-icon-phone"></i>
            联系信息
          </div>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="手机号码" prop="phone">
                <el-input v-model="form.phone" placeholder="请输入手机号码" maxlength="11" prefix-icon="el-icon-phone" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="邮箱地址" prop="email">
                <el-input v-model="form.email" placeholder="请输入邮箱地址" maxlength="50" prefix-icon="el-icon-message" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <!-- 权限设置 -->
        <div class="form-section">
          <div class="section-title">
            <i class="el-icon-key"></i>
            权限设置
          </div>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="用户角色" prop="roles">
                <el-select v-model="form.roles" multiple placeholder="请选择用户角色" style="width: 100%" @change="$forceUpdate()">
                  <el-option v-for="item in roleOptions" :key="item.id" :label="item.rolename" :value="item.rolename" :disabled="!item.status" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item v-if="form.id == undefined" label="初始密码" prop="password">
                <el-input v-model="form.password" placeholder="留空则系统自动生成" type="password" prefix-icon="el-icon-lock" />
                <div class="form-tip">留空则系统自动生成随机密码</div>
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <!-- 其他信息 -->
        <div class="form-section">
          <div class="section-title">
            <i class="el-icon-document"></i>
            其他信息
          </div>
          <el-row>
            <el-col :span="24">
              <el-form-item label="用户描述">
                <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入用户描述信息" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>
      </el-form>

      <div slot="footer" class="dialog-footer">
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
import { addUser, deleteUser, updateUser, listUser, detailUser } from '@/api/system/user'
import { formatTimestamp } from '@/utils/timestamp'
import { mapGetters } from 'vuex'

export default {
  name: 'User',
  data() {
    return {
      // 遮罩层
      loading: true,
      // 选中数组
      ids: [],
      // 非单个禁用
      single: true,
      // 非多个禁用
      multiple: true,
      // 弹出层标题
      title: '',
      // 是否显示弹出层
      open: false,
      // 表单参数
      form: {},
      // 角色选项
      roleOptions: [],
      // 用户表格数据
      userList: null,
      // 总条数
      total: 0,
      // 查询参数
      queryParams: {
        page: 1,
        perPage: 10,
        keyword: undefined,
        username: undefined,
        phone: undefined
      },
      // 表单校验
      rules: {
        username: [
          { required: true, message: '用户名称不能为空', trigger: 'blur' }
        ],
        nickname: [
          { required: true, message: '用户昵称不能为空', trigger: 'blur' }
        ],
        roles: [
          { required: true, message: '用户角色不能为空', trigger: 'blur' }
        ],
        email: [
          { required: true, message: '邮箱地址不能为空', trigger: 'blur' },
          {
            type: 'email',
            message: "'请输入正确的邮箱地址",
            trigger: ['blur', 'change']
          }
        ],
        phone: [
          { required: true, message: '手机号码不能为空', trigger: 'blur' },
          {
            pattern: /^1[3|4|5|6|7|8|9][0-9]\d{8}$/,
            message: '请输入正确的手机号码',
            trigger: 'blur'
          }
        ]
      }
    }
  },
  computed: {
    ...mapGetters(['hasPermission'])
  },
  created() {
    this.getList()
  },
  methods: {
    /** 查询用户列表 */
    getList() {
      this.loading = true
      listUser(this.queryParams).then(
        (response) => {
          this.userList = response.users.items
          this.total = response.users.total
          // 如果有角色列表，更新角色选项
          if (response.roles && Array.isArray(response.roles)) {
            this.roleOptions = response.roles.map(roleName => ({
              id: roleName,
              rolename: roleName,
              status: true
            }))
          }
          this.loading = false
        }
      )
    },
    /** 检查数组是否包含对象 */
    isObjectArray(arr) {
      return Array.isArray(arr) && arr.length > 0 && typeof arr[0] === 'object'
    },
    /** 表单重置 */
    reset() {
      this.form = {
        id: undefined,
        username: undefined,
        nickname: undefined,
        password: undefined,
        phone: undefined,
        email: undefined,
        description: undefined,
        roles: undefined,
        status: true
      }
    },
    /* 处理返回时间的时间戳转化*/
    formatTimestamp(timestamp) { // 转化时间戳
      return formatTimestamp(timestamp)
    },
    /* 处理搜索 */
    handleSearch() {
      this.queryParams.page = 1
      this.getList()
    },
    /* 处理用户更新*/
    handleUpdate(row) {
      this.reset()
      const id = row.id
      detailUser(id).then(res => {
        this.open = true
        this.title = '修改用户'
        this.form = res
        // 处理角色数据，支持新的字符串数组格式
        if (Array.isArray(res.roles)) {
          if (res.roles.length > 0 && typeof res.roles[0] === 'string') {
            // 新格式：字符串数组
            this.form.roles = res.roles
          } else {
            // 旧格式：对象数组
            this.form.roles = res.roles.map(item => item.rolename)
          }
        }
        this.form.password = res.password
      })
    },
    /* 处理用户删除*/
    handleDelete(row) {
      const userIds = row.id || this.ids
      this.$confirm(
        '是否确认删除用户编号为"' + userIds + '"的数据项?',
        '警告',
        {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
        .then(() => {
          return deleteUser(userIds)
        })
        .then(() => {
          this.getList()
          this.msgSuccess('删除成功')
        })
        .catch(() => {
          // 错误信息已由拦截器统一处理，这里不需要重复显示
        })
    },
    /* 处理重置按钮,用于重置用户密码 */
    handleResetPwd(row) {
      this.reset()
      let data = this.form
      data = row
      this.$prompt('请输入"' + row.username + '"的新密码', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消'
      })
        .then(({ value }) => {
          data.password = value
          data.roles = data.roles.map(item => item.rolename)
          updateUser(row.id, data).then(() => {
            this.msgSuccess('密码重置修改成功，新密码是：' + value)
          })
        })
        .catch(() => { })
    },
    /* 处理行的状态变化*/
    handleStatusChange(row) {
      const text = row.status ? '启用' : '停用'
      this.reset()
      let data = this.form
      data = row
      this.$confirm(
        '确认要"' + text + '""' + row.username + '"用户吗?',
        '警告',
        {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
        .then(() => {
          data.roles = data.roles.map(item => item.rolename)
          return updateUser(row.id, data)
        })
        .then(() => {
          this.msgSuccess(text + '成功')
        })
        .catch(() => {
          row.status = !row.status
        })
    },
    /* 处理selection的行选择*/
    handleSelectionChange(selection) {
      this.ids = selection.map((item) => item.id)
      this.single = selection.length !== 1
      this.multiple = !selection.length
    },
    /* 添加用户*/
    handleCreate() {
      this.reset()
      this.open = true
      this.title = '添加用户'
      this.form.password = ''
      // 角色选项已经在getList中获取，无需单独请求
    },
    /* 处理对话框的提交按钮*/
    handleSubmitForm() {
      this.$refs['form'].validate((valid) => {
        if (valid) {
          this.loading = true
          if (this.form.id !== undefined) {
            updateUser(this.form.id, this.form).then(res => {
              this.msgSuccess(`用户更新成功`)
              this.open = false
              this.getList()
            })
          } else {
            this.loading = true
            addUser(this.form).then(res => {
              this.msgSuccess(`用户[${res.username}]新增成功`)
              this.open = false
              this.getList()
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
    /* 判断这行是否是admin用户还是其他用户*/
    isUsernameAdmin(row, index) {
      return row.username !== 'admin'
    },
    /* 获取用户来源类型 */
    getUserSourceType(userSource) {
      const typeMap = {
        'local': 'success',
        'ldap': 'primary',
        'oauth': 'warning'
      }
      return typeMap[userSource] || 'info'
    },
    /* 获取用户来源文本 */
    getUserSourceText(userSource) {
      const textMap = {
        'local': '本地用户',
        'ldap': 'LDAP用户',
        'oauth': 'OAuth用户'
      }
      return textMap[userSource] || '未知'
    },
    /* 获取角色名称字符串 */
    getRoleNames(roles) {
      if (!Array.isArray(roles) || roles.length === 0) {
        return '暂无角色'
      }

      // 处理不同格式的角色数据
      const roleNames = roles.map(role => {
        if (typeof role === 'string') {
          // 字符串格式：直接返回
          return role
        } else if (typeof role === 'object' && role.name) {
          // 对象格式：返回 name 字段
          return role.name
        } else if (typeof role === 'object' && role.rolename) {
          // 对象格式：返回 rolename 字段
          return role.rolename
        } else {
          // 其他格式：尝试转换为字符串
          return String(role)
        }
      })

      return roleNames.join(' | ')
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

.no-roles,
.no-login {
  color: #c0c4cc;
  font-size: 12px;
  font-style: italic;
}

.user-form {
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
  text-align: right;

  .el-button {
    margin-left: 10px;
  }
}
</style>
