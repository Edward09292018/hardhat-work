<template>
  <div class="dashboard">
    <h1>ERC20 追踪仪表板</h1>
    
    <!-- 当前用户信息卡片 -->
    <div v-if="wallet.isConnected" class="user-card">
      <h2>我的账户</h2>
      <div class="user-info">
        <div class="info-item">
          <span class="label">地址:</span>
          <span class="value">{{ wallet.address }}</span>
        </div>
        <div class="info-item">
          <span class="label">ETH 余额:</span>
          <span class="value">{{ ethBalance || '加载中...' }}</span>
        </div>
        <div class="info-item">
          <span class="label">代币余额:</span>
          <span class="value">{{ tokenBalance || '加载中...' }}</span>
        </div>
        <div class="info-item">
          <span class="label">积分:</span>
          <span class="value">{{ userPoints || '加载中...' }}</span>
        </div>
      </div>
      <button @click="refreshUserData" :disabled="loading" class="btn-refresh">
        {{ loading ? '刷新中...' : '刷新我的数据' }}
      </button>
    </div>
    
    <div class="stats-grid">
      <div class="stat-card">
        <h3>总用户数</h3>
        <p class="stat-value">{{ totalUsers }}</p>
      </div>
      <div class="stat-card">
        <h3>总余额</h3>
        <p class="stat-value">{{ totalBalance }} ETH</p>
      </div>
      <div class="stat-card">
        <h3>总积分</h3>
        <p class="stat-value">{{ totalPoints }}</p>
      </div>
    </div>

    <div class="actions">
      <button @click="loadData" :disabled="loading" class="btn-primary">
        {{ loading ? '加载中...' : '刷新数据' }}
      </button>
    </div>

    <div v-if="error" class="error-message">
      {{ error }}
    </div>

    <div class="tables-container">
      <div class="table-section">
        <h2>用户余额</h2>
        <table class="data-table">
          <thead>
            <tr>
              <th>地址</th>
              <th>余额 (ETH)</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="[address, balance] in balanceEntries" :key="address">
              <td>
                <span class="address">{{ formatAddress(address) }}</span>
                <button @click="copyAddress(address)" class="btn-copy">复制</button>
              </td>
              <td>{{ formatWeiToEther(balance) }}</td>
              <td>
                <router-link :to="`/balance/${address}`" class="btn-link">查看详情</router-link>
              </td>
            </tr>
            <tr v-if="balanceEntries.length === 0">
              <td colspan="3" class="empty">暂无数据</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="table-section">
        <h2>用户积分</h2>
        <table class="data-table">
          <thead>
            <tr>
              <th>地址</th>
              <th>积分</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="[address, points] in pointsEntries" :key="address">
              <td>
                <span class="address">{{ formatAddress(address) }}</span>
                <button @click="copyAddress(address)" class="btn-copy">复制</button>
              </td>
              <td>{{ formatNumber(points) }}</td>
              <td>
                <button @click="calculateUserPoints(address)" :disabled="loading" class="btn-link">
                  重新计算
                </button>
              </td>
            </tr>
            <tr v-if="pointsEntries.length === 0">
              <td colspan="3" class="empty">暂无数据</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { getAllBalances, getBalance } from '../api/balance'
import { getAllPoints, calculatePoints, getPoints } from '../api/points'
import { getWalletInfo } from '../api/wallet'
import { formatAddress, formatWeiToEther, formatNumber } from '../utils/format'
import { useWalletStore } from '../stores/wallet'

const wallet = useWalletStore()
const loading = ref(false)
const error = ref('')
const balances = ref<Record<string, string>>({})
const points = ref<Record<string, string>>({})
const ethBalance = ref<string>('')
const tokenBalance = ref<string>('')
const userPoints = ref<string>('')

const balanceEntries = computed(() => Object.entries(balances.value))
const pointsEntries = computed(() => Object.entries(points.value))
const totalUsers = computed(() => balanceEntries.value.length)
const totalBalance = computed(() => {
  let total = BigInt(0)
  for (const balance of Object.values(balances.value)) {
    total += BigInt(balance)
  }
  return formatWeiToEther(total.toString())
})
const totalPoints = computed(() => {
  let total = 0
  for (const pts of Object.values(points.value)) {
    total += parseFloat(pts) || 0
  }
  return formatNumber(total.toString())
})

const loadData = async () => {
  loading.value = true
  error.value = ''
  try {
    console.log('开始加载余额和积分数据...')
    const [balanceRes, pointsRes] = await Promise.all([
      getAllBalances(),
      getAllPoints(),
    ])
    console.log('API 响应 - 余额:', balanceRes)
    console.log('API 响应 - 积分:', pointsRes)
    
    balances.value = balanceRes.balances || {}
    points.value = pointsRes.points || {}
    
    console.log('加载完成 - 余额数量:', Object.keys(balances.value).length)
    console.log('加载完成 - 积分数量:', Object.keys(points.value).length)
    
    if (Object.keys(balances.value).length === 0) {
      console.warn('警告: 余额数据为空，可能是数据库中没有数据')
    }
  } catch (err: any) {
    const errorMsg = err.response?.data?.error || err.message || '加载数据失败'
    error.value = errorMsg
    console.error('加载数据失败:', {
      error: err,
      message: errorMsg,
      response: err.response,
    })
  } finally {
    loading.value = false
  }
}

const copyAddress = (address: string) => {
  navigator.clipboard.writeText(address)
  alert('地址已复制到剪贴板')
}

const calculateUserPoints = async (address: string) => {
  loading.value = true
  try {
    await calculatePoints(address)
    await loadData()
    alert('积分计算完成')
  } catch (err: any) {
    error.value = err.message || '计算积分失败'
  } finally {
    loading.value = false
  }
}

// 加载当前用户的数据（使用新的统一接口）
const loadUserData = async () => {
  if (!wallet.isConnected || !wallet.address) return

  try {
    const walletInfo = await getWalletInfo(wallet.address)
    
    // 格式化ETH余额
    if (walletInfo.eth_balance) {
      ethBalance.value = formatWeiToEther(walletInfo.eth_balance) + ' ETH'
    } else {
      ethBalance.value = '0 ETH'
    }
    
    // 格式化代币余额
    if (walletInfo.token_balance) {
      tokenBalance.value = formatWeiToEther(walletInfo.token_balance) + ' Tokens'
    } else {
      tokenBalance.value = '0 Tokens'
    }
    
    // 格式化积分
    if (walletInfo.points) {
      userPoints.value = formatNumber(walletInfo.points)
    } else {
      userPoints.value = '0'
    }
  } catch (err: any) {
    console.error('加载钱包信息失败:', err)
    ethBalance.value = '加载失败'
    tokenBalance.value = '加载失败'
    userPoints.value = '加载失败'
  }
}

// 刷新用户数据
const refreshUserData = async () => {
  loading.value = true
  try {
    await loadUserData()
    if (wallet.address) {
      await calculatePoints(wallet.address)
      await loadUserData()
    }
  } catch (err: any) {
    error.value = err.message || '刷新失败'
  } finally {
    loading.value = false
  }
}

// 监听钱包连接状态
watch(() => wallet.isConnected, (isConnected) => {
  if (isConnected) {
    loadUserData()
  } else {
    ethBalance.value = ''
    tokenBalance.value = ''
    userPoints.value = ''
  }
})

onMounted(() => {
  loadData()
  if (wallet.isConnected) {
    loadUserData()
  }
})
</script>

<style scoped>
.dashboard {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
}

h1 {
  color: #2c3e50;
  margin-bottom: 30px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 20px;
  border-radius: 10px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.stat-card h3 {
  margin: 0 0 10px 0;
  font-size: 14px;
  opacity: 0.9;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  margin: 0;
}

.actions {
  margin-bottom: 20px;
}

.btn-primary {
  background: #42b983;
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 5px;
  cursor: pointer;
  font-size: 16px;
}

.btn-primary:hover {
  background: #35a372;
}

.btn-primary:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.error-message {
  background: #fee;
  color: #c33;
  padding: 15px;
  border-radius: 5px;
  margin-bottom: 20px;
}

.tables-container {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(500px, 1fr));
  gap: 30px;
}

.table-section {
  background: white;
  padding: 20px;
  border-radius: 10px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.table-section h2 {
  margin-top: 0;
  color: #2c3e50;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 15px;
}

.data-table th,
.data-table td {
  padding: 12px;
  text-align: left;
  border-bottom: 1px solid #eee;
}

.data-table th {
  background: #f5f5f5;
  font-weight: 600;
  color: #2c3e50;
}

.address {
  font-family: monospace;
  font-size: 14px;
}

.btn-copy {
  background: #f0f0f0;
  border: 1px solid #ddd;
  padding: 4px 8px;
  border-radius: 3px;
  cursor: pointer;
  font-size: 12px;
  margin-left: 8px;
}

.btn-copy:hover {
  background: #e0e0e0;
}

.btn-link {
  color: #42b983;
  text-decoration: none;
  background: none;
  border: none;
  cursor: pointer;
  font-size: 14px;
}

.btn-link:hover {
  text-decoration: underline;
}

.empty {
  text-align: center;
  color: #999;
  padding: 20px;
}

.user-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 24px;
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  margin-bottom: 30px;
}

.user-card h2 {
  margin: 0 0 20px 0;
  font-size: 20px;
  font-weight: 600;
}

.user-info {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.info-item .label {
  font-size: 12px;
  opacity: 0.8;
}

.info-item .value {
  font-size: 16px;
  font-weight: 500;
  font-family: monospace;
  word-break: break-all;
}

.btn-refresh {
  background: rgba(255, 255, 255, 0.2);
  color: white;
  border: 1px solid rgba(255, 255, 255, 0.3);
  padding: 10px 20px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.btn-refresh:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.3);
  transform: translateY(-2px);
}

.btn-refresh:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>

