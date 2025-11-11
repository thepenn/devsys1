<template>
  <div class="dashboard-container">
    <!-- 统计概览 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: #409EFF;">
              <i class="el-icon-folder-opened" />
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.totalProjects || 0 }}</div>
              <div class="stat-label">项目总数</div>
              <div class="stat-change positive">
                <i class="el-icon-top" /> +{{ stats.newProjects || 0 }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: #67C23A;">
              <i class="el-icon-upload" />
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.todayDeployments || 0 }}</div>
              <div class="stat-label">今日部署</div>
              <div class="stat-change positive">
                <i class="el-icon-top" /> +{{ stats.deploymentIncrease || 0 }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: #E6A23C;">
              <i class="el-icon-video-play" />
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.runningEnvs || 0 }}</div>
              <div class="stat-label">运行中环境</div>
              <div class="stat-change negative">
                <i class="el-icon-bottom" /> -{{ stats.envDecrease || 0 }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: #F56C6C;">
              <i class="el-icon-warning" />
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.alerts || 0 }}</div>
              <div class="stat-label">告警数量</div>
              <div class="stat-change negative">
                <i class="el-icon-bottom" /> -{{ stats.alertDecrease || 0 }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 图表和列表 -->
    <el-row :gutter="20" style="margin-top: 20px;">
      <!-- 部署趋势图 -->
      <el-col :span="16">
        <el-card shadow="never">
          <div slot="header">
            <span><i class="el-icon-data-line" /> 部署趋势（最近 7 天）</span>
          </div>
          <div ref="deploymentChart" style="height: 350px;" />
        </el-card>
      </el-col>

      <!-- 构建成功率 -->
      <el-col :span="8">
        <el-card shadow="never">
          <div slot="header">
            <span><i class="el-icon-pie-chart" /> 构建成功率</span>
          </div>
          <div ref="successRateChart" style="height: 350px;" />
        </el-card>
      </el-col>
    </el-row>

    <!-- 活跃项目和最近部署 -->
    <el-row :gutter="20" style="margin-top: 20px;">
      <!-- 活跃项目 -->
      <el-col :span="12">
        <el-card shadow="never">
          <div slot="header">
            <span><i class="el-icon-star-on" /> 活跃项目</span>
            <router-link to="/project/list" style="float: right; color: #409EFF; text-decoration: none;">
              查看全部 <i class="el-icon-arrow-right" />
            </router-link>
          </div>
          <div class="project-list">
            <div
              v-for="project in activeProjects"
              :key="project.id"
              class="project-item"
              @click="goToProject(project.id)"
            >
              <div class="project-info">
                <div class="project-header">
                  <i :class="getProjectIcon(project.language)" class="project-icon" />
                  <div class="project-name">{{ project.display_name || project.name }}</div>
                  <el-tag size="mini" type="info">{{ getLanguageText(project.language) }}</el-tag>
                </div>
                <div class="project-meta">
                  <span>部署 {{ project.deploy_count || 0 }} 次</span>
                  <span>最近: {{ formatRelativeTime(project.last_deploy_at) }}</span>
                </div>
                <el-progress
                  :percentage="project.health_score || 95"
                  :color="getHealthColor(project.health_score)"
                  :show-text="false"
                />
              </div>
            </div>
            <el-empty v-if="activeProjects.length === 0" description="暂无活跃项目" />
          </div>
        </el-card>
      </el-col>

      <!-- 最近部署 -->
      <el-col :span="12">
        <el-card shadow="never">
          <div slot="header">
            <span><i class="el-icon-document-copy" /> 最近部署</span>
            <router-link to="/project/deployment/center" style="float: right; color: #409EFF; text-decoration: none;">
              查看全部 <i class="el-icon-arrow-right" />
            </router-link>
          </div>
          <div class="deployment-list">
            <div
              v-for="deploy in recentDeployments"
              :key="deploy.id"
              class="deployment-item"
              @click="goToBuildDetail(deploy.project_id, deploy.build_id)"
            >
              <div class="deployment-status">
                <i v-if="deploy.status === 'success'" class="el-icon-success" style="color: #67C23A; font-size: 24px;" />
                <i v-else-if="deploy.status === 'running'" class="el-icon-loading" style="color: #409EFF; font-size: 24px;" />
                <i v-else-if="deploy.status === 'failed'" class="el-icon-error" style="color: #F56C6C; font-size: 24px;" />
              </div>
              <div class="deployment-info">
                <div class="deployment-title">
                  {{ deploy.project_name }} → {{ deploy.env_name }}
                </div>
                <div class="deployment-meta">
                  <el-tag :type="getDeployStatusType(deploy.status)" size="mini">
                    {{ getDeployStatusText(deploy.status) }}
                  </el-tag>
                  <span>{{ deploy.version }}</span>
                  <span>{{ formatRelativeTime(deploy.created_at) }}</span>
                </div>
              </div>
            </div>
            <el-empty v-if="recentDeployments.length === 0" description="暂无部署记录" />
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import * as echarts from 'echarts'

export default {
  name: 'ProjectDashboard',
  data() {
    return {
      stats: {
        totalProjects: 0,
        newProjects: 0,
        todayDeployments: 0,
        deploymentIncrease: 0,
        runningEnvs: 0,
        envDecrease: 0,
        alerts: 0,
        alertDecrease: 0
      },
      activeProjects: [],
      recentDeployments: [],
      deploymentChartInstance: null,
      successRateChartInstance: null
    }
  },
  mounted() {
    this.loadDashboardData()
    this.initCharts()
    
    // 监听窗口大小变化
    window.addEventListener('resize', this.handleResize)
  },
  beforeUnmount() {
    window.removeEventListener('resize', this.handleResize)
    if (this.deploymentChartInstance) {
      this.deploymentChartInstance.dispose()
    }
    if (this.successRateChartInstance) {
      this.successRateChartInstance.dispose()
    }
  },
  methods: {
    async loadDashboardData() {
      try {
        // 加载统计数据
        await this.loadStats()
        
        // 加载活跃项目
        await this.loadActiveProjects()
        
        // 加载最近部署
        await this.loadRecentDeployments()
      } catch (error) {
        this.$message.error('加载仪表盘数据失败')
      }
    },
    
    async loadStats() {
      try {
        // TODO: 实现后端 API /dashboard/stats
        // const response = await getDashboardStats()
        // this.stats = response.data
        
        // 临时从项目和构建列表计算
        const projectsRes = await this.$axios.get('/api/v1/pro/projects', { params: { per_page: 1000 }})
        const buildsRes = await this.$axios.get('/api/v1/pro/pipelines/builds', { 
          params: { 
            per_page: 1000,
            // 今天的时间范围
            start_time: Math.floor(new Date().setHours(0, 0, 0, 0) / 1000)
          }
        })
        
        this.stats = {
          totalProjects: projectsRes.data.total || 0,
          newProjects: 0, // 需要后端提供
          todayDeployments: buildsRes.data.total || 0,
          deploymentIncrease: 0, // 需要后端提供
          runningEnvs: 0, // 需要后端提供
          envDecrease: 0,
          alerts: 0, // 需要后端提供
          alertDecrease: 0
        }
      } catch (error) {
        console.error('加载统计数据失败', error)
      }
    },
    
    async loadActiveProjects() {
      try {
        // 获取最近有部署的项目
        const response = await this.$axios.get('/api/v1/pro/projects', {
          params: {
            per_page: 5,
            sort_by: 'last_deploy_at',
            order: 'desc'
          }
        })
        this.activeProjects = response.items || []
      } catch (error) {
        console.error('加载活跃项目失败', error)
        this.activeProjects = []
      }
    },
    
    async loadRecentDeployments() {
      try {
        const response = await this.$axios.get('/api/v1/pro/pipelines/builds', {
          params: {
            per_page: 5,
            sort_by: 'created_at',
            order: 'desc'
          }
        })
        this.recentDeployments = (response.items || []).map(build => ({
          id: build.id,
          project_id: build.project_id,
          project_name: build.project_name || 'Unknown',
          env_name: build.target_env || 'Unknown',
          build_id: build.id,
          status: build.status,
          version: build.image_tag || build.commit_id?.substring(0, 8) || 'Unknown',
          created_at: build.created_at
        }))
      } catch (error) {
        console.error('加载最近部署失败', error)
        this.recentDeployments = []
      }
    },
    
    initCharts() {
      this.initDeploymentChart()
      this.initSuccessRateChart()
    },
    
    async initDeploymentChart() {
      this.deploymentChartInstance = echarts.init(this.$refs.deploymentChart)
      
      // 获取最近7天的部署数据
      const deploymentData = await this.getDeploymentTrendData()
      
      const option = {
        tooltip: {
          trigger: 'axis'
        },
        xAxis: {
          type: 'category',
          data: deploymentData.labels
        },
        yAxis: {
          type: 'value'
        },
        series: [
          {
            name: '部署次数',
            type: 'line',
            data: deploymentData.values,
            smooth: true,
            areaStyle: {
              color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: 'rgba(64, 158, 255, 0.5)' },
                { offset: 1, color: 'rgba(64, 158, 255, 0.1)' }
              ])
            },
            itemStyle: {
              color: '#409EFF'
            }
          }
        ]
      }
      this.deploymentChartInstance.setOption(option)
    },
    
    async getDeploymentTrendData() {
      try {
        // 获取最近7天的部署统计
        const days = []
        const counts = []
        const now = new Date()
        
        for (let i = 6; i >= 0; i--) {
          const date = new Date(now)
          date.setDate(date.getDate() - i)
          const dayStart = Math.floor(new Date(date.setHours(0, 0, 0, 0)).getTime() / 1000)
          const dayEnd = Math.floor(new Date(date.setHours(23, 59, 59, 999)).getTime() / 1000)
          
          // 获取当天的部署数量
          const response = await this.$axios.get('/api/v1/pro/pipelines/builds', {
            params: {
              start_time: dayStart,
              end_time: dayEnd,
              per_page: 1
            }
          })
          
          const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
          days.push(weekdays[date.getDay()])
          counts.push(response.total || 0)
        }
        
        return { labels: days, values: counts }
      } catch (error) {
        console.error('获取部署趋势数据失败', error)
        // 返回默认数据
        return {
          labels: ['周一', '周二', '周三', '周四', '周五', '周六', '周日'],
          values: [0, 0, 0, 0, 0, 0, 0]
        }
      }
    },
    
    async initSuccessRateChart() {
      this.successRateChartInstance = echarts.init(this.$refs.successRateChart)
      
      // 获取构建状态统计
      const statusData = await this.getBuildStatusData()
      
      const option = {
        tooltip: {
          trigger: 'item',
          formatter: '{b}: {c} ({d}%)'
        },
        legend: {
          orient: 'vertical',
          left: 'left'
        },
        series: [
          {
            name: '构建状态',
            type: 'pie',
            radius: ['40%', '70%'],
            avoidLabelOverlap: false,
            itemStyle: {
              borderRadius: 10,
              borderColor: '#fff',
              borderWidth: 2
            },
            label: {
              show: true,
              formatter: '{b}: {d}%'
            },
            data: statusData
          }
        ]
      }
      this.successRateChartInstance.setOption(option)
    },
    
    async getBuildStatusData() {
      try {
        // 获取最近30天的构建统计
        const thirtyDaysAgo = Math.floor(Date.now() / 1000) - (30 * 24 * 60 * 60)
        
        const response = await this.$axios.get('/api/v1/pro/pipelines/builds', {
          params: {
            start_time: thirtyDaysAgo,
            per_page: 1000
          }
        })
        
        const builds = response.items || []
        const statusCount = {
          success: 0,
          failed: 0,
          cancelled: 0
        }
        
        builds.forEach(build => {
          if (statusCount.hasOwnProperty(build.status)) {
            statusCount[build.status]++
          }
        })
        
        return [
          { 
            value: statusCount.success, 
            name: '成功', 
            itemStyle: { color: '#67C23A' }
          },
          { 
            value: statusCount.failed, 
            name: '失败', 
            itemStyle: { color: '#F56C6C' }
          },
          { 
            value: statusCount.cancelled, 
            name: '已取消', 
            itemStyle: { color: '#E6A23C' }
          }
        ]
      } catch (error) {
        console.error('获取构建状态数据失败', error)
        return [
          { value: 0, name: '成功', itemStyle: { color: '#67C23A' }},
          { value: 0, name: '失败', itemStyle: { color: '#F56C6C' }},
          { value: 0, name: '已取消', itemStyle: { color: '#E6A23C' }}
        ]
      }
    },
    
    handleResize() {
      this.deploymentChartInstance?.resize()
      this.successRateChartInstance?.resize()
    },
    
    goToProject(projectId) {
      this.$router.push({ path: `/project/${projectId}` })
    },
    
    goToBuildDetail(projectId, buildId) {
      this.$router.push({ path: `/project/${projectId}/build/${buildId}` })
    },
    
    getProjectIcon(language) {
      const icons = {
        golang: 'el-icon-set-up',
        java: 'el-icon-coffee-cup',
        nodejs: 'el-icon-connection',
        python: 'el-icon-magic-stick'
      }
      return icons[language] || 'el-icon-folder'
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
    
    getHealthColor(score) {
      if (score >= 90) return '#67C23A'
      if (score >= 70) return '#E6A23C'
      return '#F56C6C'
    },
    
    getDeployStatusType(status) {
      const types = {
        success: 'success',
        running: 'primary',
        failed: 'danger'
      }
      return types[status] || 'info'
    },
    
    getDeployStatusText(status) {
      const texts = {
        success: '成功',
        running: '进行中',
        failed: '失败'
      }
      return texts[status] || status
    },
    
    formatRelativeTime(timestamp) {
      if (!timestamp) return '从未'
      const now = Date.now() / 1000
      const diff = now - timestamp
      
      if (diff < 60) return '刚刚'
      if (diff < 3600) return `${Math.floor(diff / 60)}分钟前`
      if (diff < 86400) return `${Math.floor(diff / 3600)}小时前`
      return `${Math.floor(diff / 86400)}天前`
    }
  }
}
</script>

<style scoped>
.dashboard-container {
  padding: 20px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  cursor: pointer;
  transition: transform 0.3s;
}

.stat-card:hover {
  transform: translateY(-5px);
}

.stat-content {
  display: flex;
  align-items: center;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  color: white;
  margin-right: 20px;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
  line-height: 1;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 8px;
  margin-bottom: 5px;
}

.stat-change {
  font-size: 12px;
}

.stat-change.positive {
  color: #67C23A;
}

.stat-change.negative {
  color: #F56C6C;
}

.project-list,
.deployment-list {
  max-height: 400px;
  overflow-y: auto;
}

.project-item {
  padding: 15px;
  border-bottom: 1px solid #EBEEF5;
  cursor: pointer;
  transition: background 0.3s;
}

.project-item:hover {
  background: #F5F7FA;
}

.project-item:last-child {
  border-bottom: none;
}

.project-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.project-icon {
  font-size: 20px;
  color: #409EFF;
}

.project-name {
  font-weight: bold;
  font-size: 15px;
  flex: 1;
}

.project-meta {
  font-size: 12px;
  color: #909399;
  margin-bottom: 8px;
  display: flex;
  gap: 15px;
}

.deployment-item {
  display: flex;
  align-items: center;
  padding: 15px;
  border-bottom: 1px solid #EBEEF5;
  cursor: pointer;
  transition: background 0.3s;
}

.deployment-item:hover {
  background: #F5F7FA;
}

.deployment-item:last-child {
  border-bottom: none;
}

.deployment-status {
  margin-right: 15px;
}

.deployment-info {
  flex: 1;
}

.deployment-title {
  font-weight: bold;
  font-size: 14px;
  margin-bottom: 6px;
}

.deployment-meta {
  font-size: 12px;
  color: #909399;
  display: flex;
  gap: 10px;
  align-items: center;
}
</style>

