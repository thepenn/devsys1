<template>
  <div class="app-container">
    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-input v-model="queryParams.keyword" placeholder="搜索角色名称、昵称或描述" class="filter-item" style="width: 300px;" clearable @keyup.enter.native="getList" />

      <el-button class="filter-item" type="primary" icon="el-icon-search" @click="getList">
        搜索
      </el-button>

      <el-button v-if="hasPermission('sys_roles_create')" class="filter-item" type="primary" icon="el-icon-plus" @click="handleCreate">
        新增角色
      </el-button>
    </div>

    <!-- 角色表格 -->
    <el-table v-loading="loading" :data="roleList" style="width: 100%; margin-top: 20px;" @selection-change="handleSelectionChange" stripe border>
      <el-table-column type="selection" width="55" align="center" :selectable="isRoleAdmin" />

      <el-table-column label="角色名称" prop="name" min-width="120" align="center" />

      <el-table-column label="角色昵称" prop="nickname" min-width="120" align="center">
        <template v-slot="scope">
          {{ scope.row.nickname || '未设置' }}
        </template>
      </el-table-column>

      <el-table-column label="描述" prop="description" min-width="150" align="center">
        <template v-slot="scope">
          {{ scope.row.description || '暂无描述' }}
        </template>
      </el-table-column>

      <el-table-column label="继承权限" min-width="150" align="center">
        <template v-slot="scope">
          <div v-if="scope.row.parents && scope.row.parents.length > 0">
            <el-tag v-for="parent in scope.row.parents" :key="parent" size="mini" type="info" style="margin: 1px;">
              {{ parent }}
            </el-tag>
          </div>
          <span v-else class="no-parents">无继承</span>
        </template>
      </el-table-column>

      <el-table-column label="关联用户" min-width="150" align="center">
        <template v-slot="scope">
          <span v-if="scope.row.users && scope.row.users.length > 0">
            {{ getUserNames(scope.row.users) }}
          </span>
          <span v-else class="no-users">无用户</span>
        </template>
      </el-table-column>

      <el-table-column label="状态" width="80" align="center">
        <template v-slot="scope">
          <el-switch v-model="scope.row.status" @change="handleStatusChange(scope.row)" :disabled="scope.row.name === 'admin'" />
        </template>
      </el-table-column>

      <el-table-column label="最后更新" min-width="150" align="center">
        <template v-slot="scope">
          <div v-if="scope.row.updated_at">
            {{ formatTimestamp(scope.row.updated_at) }}
          </div>
          <span v-else class="no-update">从未更新</span>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="160" align="center" fixed="right">
        <template v-slot="scope">
          <div style="display: flex; gap: 4px; justify-content: center; flex-wrap: nowrap;">
            <el-button v-if="hasPermission('sys_roles_update')" size="mini" type="primary" style="margin: 0; padding: 5px 8px; font-size: 12px;" @click="handleUpdate(scope.row)">
              编辑
            </el-button>
            <el-button v-if="hasPermission('sys_roles_delete') && scope.row.name !== 'admin'" size="mini" type="danger" style="margin: 0; padding: 5px 8px; font-size: 12px;" @click="handleDelete(scope.row)">
              删除
            </el-button>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <pagination v-show="total>0" :total="total" :page.sync="queryParams.page" :limit.sync="queryParams.perPage" @pagination="getList" />

    <!-- 角色信息对话框 -->
    <el-dialog :title="title" :visible.sync="open" width="900px" :close-on-click-modal="false" :close-on-press-escape="false">
      <el-form ref="form" :model="form" :rules="rules" label-width="100px" class="role-form">
        <!-- 基本信息 -->
        <div class="form-section">
          <div class="section-title">
            <i class="el-icon-user"></i>
            基本信息
          </div>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="角色名称" prop="name">
                <el-input v-model="form.name" :disabled="form.id !== undefined" placeholder="请输入角色名称" prefix-icon="el-icon-user" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="角色昵称" prop="nickname">
                <el-input v-model="form.nickname" placeholder="请输入角色昵称" prefix-icon="el-icon-s-custom" />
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
              <el-form-item label="继承权限" prop="parents">
                <el-select v-model="form.parents" multiple placeholder="请选择继承的角色" style="width: 100%" @change="$forceUpdate()">
                  <el-option v-for="item in parentOptions" :key="item.id" :label="item.name" :value="item.name" :disabled="!item.status || item.name === form.name" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="关联用户" prop="users">
                <el-select v-model="form.users" multiple placeholder="请选择关联用户" style="width: 100%">
                  <el-option v-for="user in userOptions" :key="user" :label="user" :value="user" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <!-- 权限树选择 -->
          <el-row>
            <el-col :span="24">
              <el-form-item label="接口权限" prop="permissions">
                <div class="permission-tree-container">
                  <el-tree ref="permissionTree" :data="permissionTreeData" :props="treeProps" :default-expand-all="false" :check-strictly="false" show-checkbox node-key="value" class="permission-tree" :expand-on-click-node="false"
                    @check="handlePermissionCheck" />
                  <div v-if="form.permissions && form.permissions.length > 0" class="selected-permissions-info">
                    已选择 {{ form.permissions.length }} 个权限
                  </div>
                </div>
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
              <el-form-item label="角色描述">
                <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入角色描述信息" />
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
import { addRole, deleteRole, updateRole, listRole, detailRole } from '@/api/system/role'
import { formatTimestamp } from '@/utils/timestamp'
import { mapGetters } from 'vuex'

export default {
  name: 'Role',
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
      // 权限继承选项
      parentOptions: [],
      // 用户选项
      userOptions: [],
      // 权限树数据
      permissionTreeData: [],
      // 树组件属性配置
      treeProps: {
        children: 'children',
        label: 'label'
      },
      // 表格数据
      roleList: null,
      // 总条数
      total: 0,
      // 查询参数
      queryParams: {
        page: 1,
        perPage: 10,
        keyword: undefined,
        name: undefined,
        nickname: undefined
      },
      // 表单校验
      rules: {
        name: [
          { required: true, message: '角色名称不能为空', trigger: 'blur' }
        ],
        nickname: [
          { required: true, message: '角色昵称不能为空', trigger: 'blur' }
        ],
        permissions: [
          {
            required: true,
            message: '角色需要分配权限',
            trigger: 'blur',
            validator: (rule, value, callback) => {
              if (!this.form.permissions || (Array.isArray(this.form.permissions) && this.form.permissions.length === 0)) {
                callback(new Error('角色需要分配权限'))
              } else {
                callback()
              }
            }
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
    /* 构建提交给后端的精简数据，移除多余字段（如大写 Permissions） */
    buildSubmitRoleData(source) {
      const role = source || {}
      // 规范 users -> [string]
      const users = Array.isArray(role.users)
        ? role.users.map(u => {
          if (typeof u === 'string') return u
          if (u && typeof u === 'object') return u.username || u.name || String(u)
          return String(u)
        })
        : []

      // 规范 parents -> [string]
      const parents = Array.isArray(role.parents)
        ? role.parents.map(p => (typeof p === 'string' ? p : (p && p.name) || String(p)))
        : []

      // 规范 permissions -> [string]
      const permissions = Array.isArray(role.permissions)
        ? role.permissions.map(p => {
          if (typeof p === 'string') return p
          if (p && typeof p === 'object') return p.identity || p.value || String(p)
          return String(p)
        })
        : []

      return {
        id: role.id,
        name: role.name,
        nickname: role.nickname,
        description: role.description,
        status: !!role.status,
        parents,
        users,
        permissions
      }
    },
    /* 处理返回时间的时间戳转化 */
    formatTimestamp(timestamp) { // 转化时间戳
      return formatTimestamp(timestamp)
    },
    /** 查询角色列表 */
    getList() {
      this.loading = true
      listRole(this.queryParams).then(
        (response) => {
          this.roleList = response.roles.items
          this.total = response.roles.total
          // 如果有用户列表，更新用户选项
          if (response.users && Array.isArray(response.users)) {
            this.userOptions = response.users
          }
          // 如果有权限树数据，更新权限树
          if (response.permissions && Array.isArray(response.permissions)) {
            this.permissionTreeData = response.permissions
          }
          this.loading = false
        }
      )
    },
    /** 表单重置 */
    reset() {
      this.form = {
        id: undefined,
        name: undefined,
        nickname: undefined,
        description: undefined,
        status: true,
        parents: [],
        users: [],
        permissions: []
      }
      // 清除权限树的选中状态
      this.$nextTick(() => {
        if (this.$refs.permissionTree) {
          this.$refs.permissionTree.setCheckedKeys([])
        }
      })
    },
    /* 处理角色更新*/
    handleUpdate(row) {
      this.reset()
      // 角色选项已经在getList中获取，无需单独请求
      this.parentOptions = this.roleList

      const id = row.id
      detailRole(id).then(res => {
        this.open = true
        this.title = '修改角色'
        this.form = res
        if (Array.isArray(res.users)) {
          if (res.users.length > 0 && typeof res.users[0] === 'string') {
            this.form.users = res.users
          } else {
            this.form.users = res.users.map(item => item.username)
          }
        }
        if (Array.isArray(res.parents)) {
          if (res.parents.length > 0 && typeof res.parents[0] === 'string') {
            this.form.parents = res.parents
          } else {
            this.form.parents = res.parents.map(item => item.name)
          }
        }

        if (Array.isArray(res.Permissions)) {
          if (res.Permissions.length > 0 && typeof res.Permissions[0] === 'string') {
            this.form.permissions = res.Permissions
          } else {
            this.form.permissions = res.Permissions.map(item => item.identity || item.value)
          }
        } else if (Array.isArray(res.permissions)) {
          // 兼容小写字段名
          if (res.permissions.length > 0 && typeof res.permissions[0] === 'string') {
            this.form.permissions = res.permissions
          } else {
            this.form.permissions = res.permissions.map(item => item.identity || item.value)
          }
        } else {
          this.form.permissions = []
        }

        // 设置权限树的选中状态
        this.$nextTick(() => {
          if (this.$refs.permissionTree && this.form.permissions && this.form.permissions.length > 0) {
            setTimeout(() => {
              this.$refs.permissionTree.setCheckedKeys(this.form.permissions)
            }, 150)
          }
        })
      })
    },
    /* 处理角色删除*/
    handleDelete(row) {
      const roleIds = row.id || this.ids
      this.$confirm(
        '是否确认删除角色编号为"' + roleIds + '"的数据项?',
        '警告',
        {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
        .then(() => {
          return deleteRole(roleIds)
        })
        .then(() => {
          this.getList()
          this.msgSuccess('删除成功')
        })
        .catch(() => {
          // 错误信息已由拦截器统一处理，这里不需要重复显示
        })
    },
    /* 处理行的状态变化*/
    handleStatusChange(row) {
      const text = row.status ? '启用' : '停用'
      this.reset()
      const data = this.buildSubmitRoleData(row)
      this.$confirm(
        '确认要"' + text + '""' + row.name + '"角色吗?',
        '警告',
        {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
        .then(() => {
          return updateRole(row.id, data)
        })
        .then(() => {
          this.msgSuccess(text + '成功')
        })
        .catch(() => {
          row.status = !row.status
        })
    },
    /* 处理selection的行选择 */
    handleSelectionChange(selection) {
      this.ids = selection.map((item) => item.id)
      this.single = selection.length !== 1
      this.multiple = !selection.length
    },
    /* 添加角色*/
    handleCreate() {
      this.reset()
      this.parentOptions = this.roleList
      this.open = true
      this.title = '添加角色'
      // 用户选项已经在getList中获取，无需单独请求
    },

    /* 处理对话框的提交按钮*/
    handleSubmitForm() {
      this.$refs['form'].validate((valid) => {
        if (valid) {
          const submitData = this.buildSubmitRoleData(this.form)

          this.loading = true
          if (this.form.id !== undefined) {
            updateRole(this.form.id, submitData).then(res => {
              this.msgSuccess(`角色更新成功`)
              this.open = false
              this.getList()
            })
          } else {
            this.loading = true
            addRole(submitData).then(res => {
              this.msgSuccess(`角色[${res.name}]新增成功`)
              this.open = false
              this.getList()
            })
          }
        }
      })
    },
    /* 处理对话框的取消 */
    handleCancel() {
      this.reset()
      this.open = false
    },
    /* 判断这行是否是admin角色还是其他角色*/
    isRoleAdmin(row, index) {
      return row.name !== 'admin'
    },
    /* 处理权限树选择 */
    handlePermissionCheck(data, checkedInfo) {
      const checkedKeys = checkedInfo.checkedKeys || []
      const leafNodes = checkedKeys.filter(key => {
        const isLeaf = this.isLeafNode(key, this.permissionTreeData)
        return isLeaf
      })


      this.form.permissions = leafNodes.map(permission => {
        if (typeof permission === 'string') {
          return permission
        } else if (typeof permission === 'object' && permission.identity) {
          return permission.identity
        } else if (typeof permission === 'object' && permission.value) {
          return permission.value
        } else {
          return String(permission)
        }
      })

      this.$nextTick(() => {
        if (this.$refs.form) {
          this.$refs.form.clearValidate('permissions')
        }
      })
    },
    /* 判断是否为叶子节点 */
    isLeafNode(nodeKey, treeData) {
      const findNode = (nodes) => {
        for (const node of nodes) {
          if (node.value === nodeKey) {
            // 叶子节点：没有children或者children为空数组
            return !node.children || node.children.length === 0
          }
          if (node.children && node.children.length > 0) {
            const result = findNode(node.children)
            if (result !== null) {
              return result
            }
          }
        }
        return null
      }

      const result = findNode(treeData)
      return result !== null ? result : false // 如果找不到节点，认为不是叶子节点
    },
    /* 获取用户名称字符串 */
    getUserNames(users) {
      if (!Array.isArray(users) || users.length === 0) {
        return '无用户'
      }

      // 处理不同格式的用户数据
      const userNames = users.map(user => {
        if (typeof user === 'string') {
          // 字符串格式：直接返回
          return user
        } else if (typeof user === 'object' && user.username) {
          // 对象格式：返回 username 字段
          return user.username
        } else if (typeof user === 'object' && user.name) {
          // 对象格式：返回 name 字段
          return user.name
        } else {
          // 其他格式：尝试转换为字符串
          return String(user)
        }
      })

      return userNames.join(' | ')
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

.no-parents,
.no-users,
.no-update {
  color: #c0c4cc;
  font-size: 12px;
  font-style: italic;
}

.role-form {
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
}

.dialog-footer {
  text-align: right;

  .el-button {
    margin-left: 10px;
  }
}

/* 权限树样式 */
.permission-tree-container {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 12px;
  background-color: #fafafa;
  max-height: 400px;
  overflow: hidden;
}

.permission-tree {
  max-height: 320px;
  overflow-y: auto;
  background-color: white;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 8px;
}

.permission-tree ::v-deep .el-tree-node__content {
  height: 32px;
  line-height: 32px;
}

.permission-tree ::v-deep .el-tree-node__label {
  font-size: 14px;
  color: #606266;
}

.permission-tree ::v-deep .el-tree-node__expand-icon {
  color: #c0c4cc;
}

.permission-tree ::v-deep .el-tree-node__expand-icon.expanded {
  color: #409eff;
}

/* 隐藏叶子节点的展开图标 */
.permission-tree ::v-deep .el-tree-node__expand-icon.is-leaf {
  color: transparent;
  cursor: default;
}

.permission-tree ::v-deep .el-checkbox__inner {
  border-radius: 3px;
}

.permission-tree ::v-deep .el-tree-node:hover {
  background-color: #f5f7fa;
}

.permission-tree ::v-deep .el-tree-node__content:hover {
  background-color: transparent;
}

/* 已选择权限信息样式 */
.selected-permissions-info {
  margin-top: 8px;
  padding: 8px 12px;
  background-color: #f0f9ff;
  border: 1px solid #b3d8ff;
  border-radius: 4px;
  color: #409eff;
  font-size: 12px;
  text-align: center;
}
</style>
