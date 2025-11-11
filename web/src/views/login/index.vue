<template>
  <div class="login-container">
    <div class="login-card">
      <div class="title-container">
        <h3 class="title">Devops系统</h3>
      </div>

      <el-form ref="loginForm" :model="loginForm" :rules="loginRules" class="login-form" autocomplete="on">
        <el-form-item prop="auth_type">
          <label class="form-label">认证方式 *</label>
          <el-select 
            v-model="loginForm.auth_type" 
            placeholder="请选择认证方式" 
            class="form-select"
          >
            <el-option label="本地认证" value="local"></el-option>
            <el-option label="LDAP认证" value="ldap"></el-option>
          </el-select>
        </el-form-item>

        <el-form-item prop="username">
          <label class="form-label">用户名或邮箱 *</label>
          <el-input 
            ref="username" 
            v-model="loginForm.username" 
            placeholder="请输入用户名或邮箱" 
            name="username" 
            type="text" 
            tabindex="1" 
            autocomplete="on"
            class="form-input"
          />
        </el-form-item>

        <el-tooltip v-model="capsTooltip" content="Caps lock is On" placement="right" manual>
          <el-form-item prop="password">
            <label class="form-label">密码 *</label>
            <el-input
              :key="passwordType"
              ref="password"
              v-model="loginForm.password"
              :type="passwordType"
              placeholder="请输入密码"
              name="password"
              tabindex="2"
              autocomplete="on"
              class="form-input"
              @keyup.native="checkCapslock"
              @blur="capsTooltip = false"
              @keyup.enter.native="handleLogin"
            >
              <template #suffix>
                <span class="show-pwd" @click="showPwd">
                  <svg-icon :icon-class="passwordType === 'password' ? 'eye' : 'eye-open'" />
                </span>
              </template>
            </el-input>
          </el-form-item>
        </el-tooltip>


        <el-button 
          :loading="loading" 
          type="primary" 
          class="login-button" 
          @click.native.prevent="handleLogin"
        >
          登录
        </el-button>
      </el-form>
    </div>
  </div>
</template>

<script>

export default {
  name: 'Login',
  data() {
    const validatePassword = (rule, value, callback) => {
      if (value.length < 6) {
        callback(new Error('The password can not be less than 6 digits'))
      } else {
        callback()
      }
    }
    return {
      loginForm: {
        username: '',
        password: '',
        auth_type: 'local'
      },
      loginRules: {
        username: [
          { required: true, trigger: 'blur' }
        ],
        password: [
          { required: true, trigger: 'blur', validator: validatePassword }
        ],
        auth_type: [
          { required: true, trigger: 'change' }
        ]
      },
      passwordType: 'password',
      capsTooltip: false,
      loading: false,
      redirect: undefined,
      otherQuery: {}
    }
  },
  watch: {
    $route: {
      handler: function(route) {
        const query = route.query
        if (query) {
          this.redirect = query.redirect
          this.otherQuery = this.getOtherQuery(query)
        }
      },
      immediate: true
    }
  },
  created() {
    // window.addEventListener('storage', this.afterQRScan)
  },
  mounted() {
    if (this.loginForm.username === '') {
      this.$refs.username.focus()
    } else if (this.loginForm.password === '') {
      this.$refs.password.focus()
    }
  },
  destroyed() {
    // window.removeEventListener('storage', this.afterQRScan)
  },
  methods: {
    checkCapslock(e) {
      const { key } = e
      this.capsTooltip = key && key.length === 1 && key >= 'A' && key <= 'Z'
    },
    showPwd() {
      if (this.passwordType === 'password') {
        this.passwordType = ''
      } else {
        this.passwordType = 'password'
      }
      this.$nextTick(() => {
        this.$refs.password.focus()
      })
    },
    async handleLogin() {
      this.$refs.loginForm.validate(async (valid) => {
        if (valid) {
          this.loading = true
          try {
            // 使用RSA加密密码
            const { encryptUserPassword } = await import('@/utils/rsa')
            const encryptedPassword = await encryptUserPassword(this.loginForm.password)
            
            
            // 创建登录数据
            const loginData = {
              username: this.loginForm.username,
              password: encryptedPassword,
              auth_type: this.loginForm.auth_type
            }
            
            await this.$store.dispatch('user/login', loginData)
            
            this.$router.push({
              path: '/',
              query: this.otherQuery
            })
          } catch (error) {
            console.error('登录失败:', error)
            this.$message.error('登录失败，请检查用户名和密码')
          } finally {
            this.loading = false
          }
        } else {
          return false
        }
      })
    },
    getOtherQuery(query) {
      return Object.keys(query).reduce((acc, cur) => {
        if (cur !== 'redirect') {
          acc[cur] = query[cur]
        }
        return acc
      }, {})
    }
  }
}
</script>

<style lang="scss">
/* 全局样式重置 */
.login-container {
  .el-input {
    .el-input__inner {
      border: 1px solid #dcdfe6;
      border-radius: 4px;
      padding: 0 15px;
      height: 40px;
      line-height: 40px;
      font-size: 14px;
      color: #606266;
      background-color: #fff;
      transition: border-color 0.2s cubic-bezier(0.645, 0.045, 0.355, 1);

      &:focus {
        border-color: #409eff;
        outline: none;
      }
    }
  }

  .el-select {
    width: 100%;
    
    .el-input__inner {
      border: 1px solid #dcdfe6;
      border-radius: 4px;
      padding: 0 15px;
      height: 40px;
      line-height: 40px;
      font-size: 14px;
      color: #606266;
      background-color: #fff;
    }
  }

  .el-button {
    border-radius: 4px;
    font-size: 14px;
    font-weight: 500;
    height: 40px;
    line-height: 40px;
    padding: 0 20px;
  }

  .el-form-item {
    margin-bottom: 20px;
  }
}
</style>

<style lang="scss" scoped>
.login-container {
  min-height: 100vh;
  width: 100%;
  background: linear-gradient(135deg, #1a1a1a 0%, #2d2d2d 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  box-sizing: border-box;
}

.login-card {
  background: #ffffff;
  border-radius: 12px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
  padding: 40px;
  width: 100%;
  max-width: 400px;
  position: relative;
}

.title-container {
  text-align: center;
  margin-bottom: 30px;

  .title {
    font-size: 24px;
    color: #333333;
    margin: 0;
    font-weight: 600;
    letter-spacing: 0.5px;
  }
}

.login-form {
  .form-label {
    display: block;
    font-size: 14px;
    color: #606266;
    margin-bottom: 8px;
    font-weight: 500;
  }

  .form-input {
    width: 100%;
  }

  .form-select {
    width: 100%;
  }


  .login-button {
    width: 100%;
    height: 45px;
    font-size: 16px;
    font-weight: 600;
    background: linear-gradient(135deg, #409eff 0%, #66b1ff 100%);
    border: none;
    border-radius: 6px;
    margin-top: 10px;
    transition: all 0.3s ease;

    &:hover {
      background: linear-gradient(135deg, #66b1ff 0%, #409eff 100%);
      transform: translateY(-1px);
      box-shadow: 0 4px 12px rgba(64, 158, 255, 0.4);
    }

    &:active {
      transform: translateY(0);
    }
  }

  .show-pwd {
    cursor: pointer;
    color: #c0c4cc;
    font-size: 16px;
    transition: color 0.2s;

    &:hover {
      color: #409eff;
    }
  }
}

/* 响应式设计 */
@media (max-width: 480px) {
  .login-container {
    padding: 10px;
  }

  .login-card {
    padding: 30px 20px;
    margin: 0;
  }

  .title-container .title {
    font-size: 20px;
  }
}

/* 加载状态样式 */
.login-button.is-loading {
  background: #a0cfff;
  cursor: not-allowed;
}
</style>
