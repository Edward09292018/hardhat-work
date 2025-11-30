<template>
  <div class="balance-detail">
    <div class="header">
      <router-link to="/" class="back-link">← 返回</router-link>
      <h1>余额详情</h1>
    </div>

    <div v-if="loading" class="loading">加载中...</div>
    <div v-else-if="error" class="error-message">{{ error }}</div>
    <div v-else>
      <div class="info-card">
        <h2>地址信息</h2>
        <div class="info-item">
          <label>地址:</label>
          <span class="address">{{ address }}</span>
          <button @click="copyAddress" class="btn-copy">复制</button>
        </div>
        <div class="info-item">
          <label>ETH 余额:</label>
          <span class="balance-value">{{ ethBalance || '加载中...' }}</span>
        </div>
        <div class="info-item">
          <label>代币余额:</label>
          <span class="balance-value">{{ tokenBalance || '加载中...' }}</span>
        </div>
        <div class="info-item" v-if="points">
          <label>当前积分:</label>
          <span class="points-value">{{ formatNumber(points) }}</span>
        </div>
      </div>

      <div class="history-section">
        <h2>余额变动历史</h2>
        <div class="actions">
          <button @click="loadHistory" :disabled="loadingHistory" class="btn-primary">
            {{ loadingHistory ? '加载中...' : '刷新历史' }}
          </button>
        </div>
        <table class="history-table">
          <thead>
            <tr>
              <th>操作类型</th>
              <th>区块号</th>
              <th>交易哈希</th>
              <th>发送方</th>
              <th>接收方</th>
              <th>金额</th>
              <th>变动前余额</th>
              <th>变动后余额</th>
              <th>时间</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in history" :key="item.transaction_hash">
              <td>
                <span 
                  class="operation-type" 
                  :style="{ color: getOperationTypeColor(item.operation_type || 'transfer') }"
                >
                  {{ formatOperationType(item.operation_type || 'transfer') }}
                </span>
              </td>
              <td>{{ item.block_number }}</td>
              <td>
                <span class="hash">{{ formatAddress(item.transaction_hash) }}</span>
              </td>
              <td>
                <span class="address">{{ formatAddress(item.from_address) }}</span>
              </td>
              <td>
                <span class="address">{{ formatAddress(item.to_address) }}</span>
              </td>
              <td>{{ formatWeiToEther(item.amount) }} ETH</td>
              <td>{{ formatWeiToEther(item.balance_before) }} ETH</td>
              <td>{{ formatWeiToEther(item.balance_after) }} ETH</td>
              <td>{{ formatDateTime(item.created_at) }}</td>
            </tr>
            <tr v-if="history.length === 0">
              <td colspan="9" class="empty">暂无历史记录</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getBalanceHistory, type BalanceHistoryItem } from '../api/balance'
import { getWalletInfo } from '../api/wallet'
import { formatAddress, formatWeiToEther, formatNumber, formatDateTime, formatOperationType, getOperationTypeColor } from '../utils/format'

const route = useRoute()
const address = ref(route.params.address as string)
const ethBalance = ref('')
const tokenBalance = ref('')
const points = ref('')
const history = ref<BalanceHistoryItem[]>([])
const loading = ref(false)
const loadingHistory = ref(false)
const error = ref('')

const loadBalance = async () => {
  loading.value = true
  error.value = ''
  try {
    const walletInfo = await getWalletInfo(address.value)
    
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
    
    // 积分
    if (walletInfo.points) {
      points.value = walletInfo.points
    } else {
      points.value = '0'
    }
  } catch (err: any) {
    error.value = err.message || '加载钱包信息失败'
  } finally {
    loading.value = false
  }
}

const loadHistory = async () => {
  loadingHistory.value = true
  try {
    const res = await getBalanceHistory(address.value, 100)
    history.value = res.history || []
  } catch (err: any) {
    error.value = err.message || '加载历史失败'
  } finally {
    loadingHistory.value = false
  }
}

const copyAddress = () => {
  navigator.clipboard.writeText(address.value)
  alert('地址已复制到剪贴板')
}

onMounted(() => {
  loadBalance()
  loadHistory()
})
</script>

<style scoped>
.balance-detail {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
}

.header {
  margin-bottom: 30px;
}

.back-link {
  color: #42b983;
  text-decoration: none;
  margin-bottom: 10px;
  display: inline-block;
}

.back-link:hover {
  text-decoration: underline;
}

h1 {
  color: #2c3e50;
  margin: 10px 0;
}

.loading {
  text-align: center;
  padding: 40px;
  color: #999;
}

.error-message {
  background: #fee;
  color: #c33;
  padding: 15px;
  border-radius: 5px;
  margin-bottom: 20px;
}

.info-card {
  background: white;
  padding: 25px;
  border-radius: 10px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  margin-bottom: 30px;
}

.info-card h2 {
  margin-top: 0;
  color: #2c3e50;
}

.info-item {
  display: flex;
  align-items: center;
  margin: 15px 0;
  gap: 10px;
}

.info-item label {
  font-weight: 600;
  min-width: 100px;
  color: #666;
}

.address {
  font-family: monospace;
  font-size: 14px;
  color: #2c3e50;
}

.balance-value {
  font-size: 24px;
  font-weight: bold;
  color: #42b983;
}

.points-value {
  font-size: 20px;
  font-weight: bold;
  color: #667eea;
}

.btn-copy {
  background: #f0f0f0;
  border: 1px solid #ddd;
  padding: 4px 8px;
  border-radius: 3px;
  cursor: pointer;
  font-size: 12px;
}

.btn-copy:hover {
  background: #e0e0e0;
}

.history-section {
  background: white;
  padding: 25px;
  border-radius: 10px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.history-section h2 {
  margin-top: 0;
  color: #2c3e50;
}

.actions {
  margin-bottom: 15px;
}

.btn-primary {
  background: #42b983;
  color: white;
  border: none;
  padding: 8px 16px;
  border-radius: 5px;
  cursor: pointer;
}

.btn-primary:hover {
  background: #35a372;
}

.btn-primary:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.history-table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 15px;
  font-size: 14px;
}

.history-table th,
.history-table td {
  padding: 10px;
  text-align: left;
  border-bottom: 1px solid #eee;
}

.history-table th {
  background: #f5f5f5;
  font-weight: 600;
  color: #2c3e50;
  position: sticky;
  top: 0;
}

.hash {
  font-family: monospace;
  font-size: 12px;
}

.operation-type {
  font-weight: 600;
  font-size: 13px;
  padding: 4px 8px;
  border-radius: 4px;
  display: inline-block;
}

.empty {
  text-align: center;
  color: #999;
  padding: 20px;
}
</style>

