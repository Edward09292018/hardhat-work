<template>
  <div class="token-operations">
    <h1>代币操作</h1>

    <!-- 代币信息卡片 -->
    <div v-if="token.tokenInfo" class="token-info-card">
      <h2>代币信息</h2>
      <div class="info-grid">
        <div class="info-item">
          <span class="label">名称:</span>
          <span class="value">{{ token.tokenInfo.name }}</span>
        </div>
        <div class="info-item">
          <span class="label">符号:</span>
          <span class="value">{{ token.tokenInfo.symbol }}</span>
        </div>
        <div class="info-item">
          <span class="label">我的余额:</span>
          <span class="value">{{ token.tokenInfo.balance }} {{ token.tokenInfo.symbol }}</span>
        </div>
        <div class="info-item">
          <span class="label">总供应量:</span>
          <span class="value">{{ formatNumber(token.tokenInfo.totalSupply) }} {{ token.tokenInfo.symbol }}</span>
        </div>
      </div>
      <button @click="refreshTokenInfo" :disabled="token.loading" class="btn-refresh">
        {{ token.loading ? '加载中...' : '刷新信息' }}
      </button>
    </div>

    <!-- 操作卡片 -->
    <div class="operations-grid">
      <!-- 转账 -->
      <div class="operation-card">
        <h3>转账代币</h3>
        <form @submit.prevent="handleTransfer" class="operation-form">
          <div class="form-group">
            <label>接收地址:</label>
            <input
              v-model="transferForm.to"
              type="text"
              placeholder="0x..."
              required
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label>数量:</label>
            <input
              v-model="transferForm.amount"
              type="number"
              step="0.000001"
              min="0"
              placeholder="0.0"
              required
              class="form-input"
            />
          </div>
          <button type="submit" :disabled="!wallet.isConnected || token.loading" class="btn-submit">
            {{ token.loading ? '处理中...' : '转账' }}
          </button>
        </form>
        <div v-if="transferResult" class="result-success">
          交易成功！哈希: {{ formatAddress(transferResult) }}
          <button @click="copyHash(transferResult)" class="btn-copy">复制</button>
        </div>
      </div>

      <!-- 销毁 -->
      <div class="operation-card">
        <h3>销毁代币</h3>
        <form @submit.prevent="handleBurn" class="operation-form">
          <div class="form-group">
            <label>销毁数量:</label>
            <input
              v-model="burnForm.amount"
              type="number"
              step="0.000001"
              min="0"
              placeholder="0.0"
              required
              class="form-input"
            />
          </div>
          <button type="submit" :disabled="!wallet.isConnected || token.loading" class="btn-submit">
            {{ token.loading ? '处理中...' : '销毁' }}
          </button>
        </form>
        <div v-if="burnResult" class="result-success">
          交易成功！哈希: {{ formatAddress(burnResult) }}
          <button @click="copyHash(burnResult)" class="btn-copy">复制</button>
        </div>
      </div>

      <!-- 铸造（仅owner） -->
      <div v-if="isOwner" class="operation-card owner-card">
        <h3>铸造代币 <span class="owner-badge">Owner Only</span></h3>
        <form @submit.prevent="handleMint" class="operation-form">
          <div class="form-group">
            <label>接收地址:</label>
            <input
              v-model="mintForm.to"
              type="text"
              placeholder="0x..."
              required
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label>铸造数量:</label>
            <input
              v-model="mintForm.amount"
              type="number"
              step="0.000001"
              min="0"
              placeholder="0.0"
              required
              class="form-input"
            />
          </div>
          <button type="submit" :disabled="!wallet.isConnected || token.loading" class="btn-submit">
            {{ token.loading ? '处理中...' : '铸造' }}
          </button>
        </form>
        <div v-if="mintResult" class="result-success">
          交易成功！哈希: {{ formatAddress(mintResult) }}
          <button @click="copyHash(mintResult)" class="btn-copy">复制</button>
        </div>
      </div>
    </div>

    <!-- 错误提示 -->
    <div v-if="token.error" class="error-message">
      <p><strong>错误:</strong></p>
      <pre class="error-text">{{ token.error }}</pre>
      <div class="error-help">
        <p><strong>可能的解决方案:</strong></p>
        <ul>
          <li>确保 Hardhat 网络正在运行: <code>npx hardhat node</code></li>
          <li>重新部署合约: <code>cd erc20-contract && npx hardhat run scripts/deployAndInteract.js --network localhost</code></li>
          <li>检查合约地址是否正确 (当前: <code>{{ contractAddress || '加载中...' }}</code>)</li>
          <li>检查 RPC URL 配置是否正确 (默认: http://127.0.0.1:8545)</li>
          <li>查看浏览器控制台获取更多调试信息</li>
          <li>刷新页面重试</li>
        </ul>
      </div>
    </div>

    <!-- 未连接钱包提示 -->
    <div v-if="!wallet.isConnected" class="warning-message">
      请先连接钱包以进行代币操作
    </div>

    <!-- Owner 状态提示 -->
    <div v-if="wallet.isConnected && !isOwner" class="info-message">
      <p>当前账户不是合约 Owner，无法使用铸造功能</p>
      <p class="small-text">当前地址: {{ wallet.address }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useTokenStore } from '../stores/token'
import { useWalletStore } from '../stores/wallet'
import { formatAddress, formatNumber } from '../utils/format'
import { getConfig } from '../config/contract'

const contractAddress = ref('')

const token = useTokenStore()
const wallet = useWalletStore()

const isOwner = ref(false)

const transferForm = ref({
  to: '',
  amount: '',
})

const burnForm = ref({
  amount: '',
})

const mintForm = ref({
  to: '',
  amount: '',
})

const transferResult = ref<string>('')
const burnResult = ref<string>('')
const mintResult = ref<string>('')

const handleTransfer = async () => {
  transferResult.value = ''
  try {
    if (!wallet.isConnected || !wallet.provider) {
      throw new Error('请先连接钱包')
    }

    // 从后端获取交易数据
    const txData = await token.prepareTransferTransaction(
      transferForm.value.to,
      transferForm.value.amount
    )

    // 使用钱包签名并发送交易
    const signer = await wallet.provider.getSigner()
    const tx = await signer.sendTransaction({
      to: txData.to,
      data: txData.data,
    })
    
    const receipt = await tx.wait()
    transferResult.value = receipt.hash
    transferForm.value = { to: '', amount: '' }
    
    // 刷新代币信息
    await refreshTokenInfo()
    alert('转账成功！')
  } catch (err: any) {
    alert(err.message || '转账失败')
  }
}

const handleBurn = async () => {
  burnResult.value = ''
  try {
    if (!wallet.isConnected || !wallet.provider) {
      throw new Error('请先连接钱包')
    }

    // 从后端获取交易数据
    const txData = await token.prepareBurnTransaction(burnForm.value.amount)

    // 使用钱包签名并发送交易
    const signer = await wallet.provider.getSigner()
    const tx = await signer.sendTransaction({
      to: txData.to,
      data: txData.data,
    })
    
    const receipt = await tx.wait()
    burnResult.value = receipt.hash
    burnForm.value = { amount: '' }
    
    // 刷新代币信息
    await refreshTokenInfo()
    alert('销毁成功！')
  } catch (err: any) {
    alert(err.message || '销毁失败')
  }
}

const handleMint = async () => {
  mintResult.value = ''
  try {
    if (!wallet.isConnected || !wallet.provider) {
      throw new Error('请先连接钱包')
    }

    // 从后端获取交易数据
    const txData = await token.prepareMintTransaction(
      mintForm.value.to,
      mintForm.value.amount
    )

    // 使用钱包签名并发送交易
    const signer = await wallet.provider.getSigner()
    const tx = await signer.sendTransaction({
      to: txData.to,
      data: txData.data,
    })
    
    const receipt = await tx.wait()
    mintResult.value = receipt.hash
    mintForm.value = { to: '', amount: '' }
    
    // 刷新代币信息
    await refreshTokenInfo()
    alert('铸造成功！')
  } catch (err: any) {
    alert(err.message || '铸造失败')
  }
}

const refreshTokenInfo = async () => {
  try {
    await token.loadTokenInfo()
    
    // 获取合约地址和所有者
    const config = await getConfig()
    contractAddress.value = config.contract_addr
    
    // 检查是否是 owner
    if (wallet.isConnected && wallet.address) {
      try {
        const { getTokenOwner } = await import('../api/token')
        const ownerResponse = await getTokenOwner()
        isOwner.value = ownerResponse.owner.toLowerCase() === wallet.address.toLowerCase()
      } catch (err) {
        console.warn('获取合约所有者失败:', err)
        isOwner.value = false
      }
    }
  } catch (err) {
    console.error('刷新代币信息失败:', err)
  }
}

const copyHash = (hash: string) => {
  navigator.clipboard.writeText(hash)
  alert('交易哈希已复制')
}

// 监听钱包连接状态
watch(() => wallet.isConnected, async (isConnected) => {
  if (isConnected) {
    await refreshTokenInfo()
  } else {
    isOwner.value = false
    contractAddress.value = ''
  }
})

onMounted(async () => {
  try {
    await refreshTokenInfo()
  } catch (err) {
    console.error('初始化代币信息失败:', err)
  }
})
</script>

<style scoped>
.token-operations {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
}

h1 {
  color: #2c3e50;
  margin-bottom: 30px;
}

.token-info-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 24px;
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  margin-bottom: 30px;
}

.token-info-card h2 {
  margin: 0 0 20px 0;
  font-size: 20px;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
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
}

.btn-refresh:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.operations-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.operation-card {
  background: white;
  padding: 24px;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.operation-card.owner-card {
  border: 2px solid #f59e0b;
}

.operation-card h3 {
  margin: 0 0 20px 0;
  color: #2c3e50;
  display: flex;
  align-items: center;
  gap: 10px;
}

.owner-badge {
  background: #f59e0b;
  color: white;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.operation-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-group label {
  font-size: 14px;
  font-weight: 500;
  color: #2c3e50;
}

.form-input {
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
  font-family: monospace;
  transition: border-color 0.3s;
}

.form-input:focus {
  outline: none;
  border-color: #667eea;
}

.btn-submit {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  padding: 12px 24px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 16px;
  font-weight: 500;
  transition: all 0.3s;
}

.btn-submit:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(102, 126, 234, 0.3);
}

.btn-submit:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.result-success {
  margin-top: 16px;
  padding: 12px;
  background: #d1fae5;
  color: #065f46;
  border-radius: 6px;
  font-size: 14px;
  font-family: monospace;
  word-break: break-all;
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn-copy {
  background: #10b981;
  color: white;
  border: none;
  padding: 4px 8px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
}

.btn-copy:hover {
  background: #059669;
}

.error-message {
  background: #fee;
  color: #c33;
  padding: 15px;
  border-radius: 6px;
  margin-bottom: 20px;
}

.error-message p {
  margin: 0 0 10px 0;
}

.error-text {
  background: rgba(0, 0, 0, 0.05);
  padding: 10px;
  border-radius: 4px;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: monospace;
  font-size: 13px;
  margin: 10px 0;
}

.error-help code {
  background: rgba(0, 0, 0, 0.1);
  padding: 2px 6px;
  border-radius: 3px;
  font-family: monospace;
  font-size: 12px;
}

.error-help {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid rgba(204, 51, 51, 0.2);
}

.error-help p {
  margin: 5px 0;
  font-size: 14px;
}

.error-help ul {
  margin: 10px 0 0 20px;
  padding: 0;
}

.error-help li {
  margin: 5px 0;
  font-size: 13px;
}

.warning-message {
  background: #fef3c7;
  color: #92400e;
  padding: 15px;
  border-radius: 6px;
  text-align: center;
  font-weight: 500;
}

.info-message {
  background: #dbeafe;
  color: #1e40af;
  padding: 15px;
  border-radius: 6px;
  margin-top: 20px;
}

.info-message p {
  margin: 5px 0;
}

.info-message .small-text {
  font-size: 12px;
  font-family: monospace;
  opacity: 0.8;
}
</style>

