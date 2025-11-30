import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { BrowserProvider } from 'ethers'
import { saveWalletInfo } from '../api/wallet'

export interface WalletState {
  address: string | null
  isConnected: boolean
  chainId: number | null
  balance: string | null
}

export const useWalletStore = defineStore('wallet', () => {
  const address = ref<string | null>(null)
  const isConnected = ref(false)
  const chainId = ref<number | null>(null)
  const balance = ref<string | null>(null)
  const provider = ref<BrowserProvider | null>(null)

  // 计算属性
  const shortAddress = computed(() => {
    if (!address.value) return ''
    return `${address.value.slice(0, 6)}...${address.value.slice(-4)}`
  })

  // 检查是否已安装 MetaMask
  const checkMetaMask = (): boolean => {
    return typeof window !== 'undefined' && typeof (window as any).ethereum !== 'undefined'
  }

  // 连接钱包
  const connect = async (): Promise<void> => {
    if (!checkMetaMask()) {
      throw new Error('请安装 MetaMask 钱包')
    }

    try {
      const ethereum = (window as any).ethereum
      
      // 请求连接账户
      const accounts = await ethereum.request({ method: 'eth_requestAccounts' })
      
      if (accounts.length === 0) {
        throw new Error('用户拒绝了连接请求')
      }

      // 创建 provider
      const browserProvider = new BrowserProvider(ethereum)
      provider.value = browserProvider

      // 获取账户信息
      const signer = await browserProvider.getSigner()
      const userAddress = await signer.getAddress()
      address.value = userAddress

      // 获取网络信息
      const network = await browserProvider.getNetwork()
      chainId.value = Number(network.chainId)

      // 获取余额
      await updateBalance()

      isConnected.value = true

      // 保存钱包信息到数据库（余额和积分）
      try {
        await saveWalletInfoToDB(userAddress)
      } catch (error) {
        console.warn('保存钱包信息到数据库失败:', error)
        // 不阻断连接流程，只记录警告
      }

      // 监听账户变化
      ethereum.on('accountsChanged', handleAccountsChanged)
      ethereum.on('chainChanged', handleChainChanged)
    } catch (error: any) {
      console.error('连接钱包失败:', error)
      throw new Error(error.message || '连接钱包失败')
    }
  }

  // 断开连接
  const disconnect = (): void => {
    address.value = null
    isConnected.value = false
    chainId.value = null
    balance.value = null
    provider.value = null

    // 移除监听器
    if (typeof window !== 'undefined' && (window as any).ethereum) {
      const ethereum = (window as any).ethereum
      ethereum.removeListener('accountsChanged', handleAccountsChanged)
      ethereum.removeListener('chainChanged', handleChainChanged)
    }
  }

  // 更新余额
  const updateBalance = async (): Promise<void> => {
    if (!provider.value || !address.value) return

    try {
      const balanceWei = await provider.value.getBalance(address.value)
      balance.value = balanceWei.toString()
    } catch (error) {
      console.error('获取余额失败:', error)
    }
  }

  // 保存钱包信息到数据库
  const saveWalletInfoToDB = async (userAddress: string): Promise<void> => {
    try {
      const result = await saveWalletInfo(userAddress)
      console.log('钱包信息已保存到数据库:', result)
    } catch (error: any) {
      console.error('保存钱包信息失败:', error)
      throw error
    }
  }

  // 处理账户变化
  const handleAccountsChanged = (accounts: string[]): void => {
    if (accounts.length === 0) {
      disconnect()
    } else {
      const newAddress = accounts[0] || null
      address.value = newAddress
      updateBalance()
      // 账户变化时也保存到数据库
      if (newAddress) {
        saveWalletInfoToDB(newAddress).catch(err => {
          console.warn('保存钱包信息到数据库失败:', err)
        })
      }
    }
  }

  // 处理链变化
  const handleChainChanged = (chainIdHex: string): void => {
    chainId.value = parseInt(chainIdHex, 16)
    updateBalance()
  }

  // 初始化：检查是否已连接
  const init = async (): Promise<void> => {
    if (!checkMetaMask()) return

    try {
      const ethereum = (window as any).ethereum
      const accounts = await ethereum.request({ method: 'eth_accounts' })
      
      if (accounts.length > 0) {
        const browserProvider = new BrowserProvider(ethereum)
        provider.value = browserProvider
        
        const signer = await browserProvider.getSigner()
        const userAddress = await signer.getAddress()
        address.value = userAddress

        const network = await browserProvider.getNetwork()
        chainId.value = Number(network.chainId)

        await updateBalance()
        isConnected.value = true

        // 保存钱包信息到数据库（余额和积分）
        try {
          await saveWalletInfoToDB(userAddress)
        } catch (error) {
          console.warn('保存钱包信息到数据库失败:', error)
          // 不阻断初始化流程，只记录警告
        }

        // 监听变化
        ethereum.on('accountsChanged', handleAccountsChanged)
        ethereum.on('chainChanged', handleChainChanged)
      }
    } catch (error) {
      console.error('初始化钱包失败:', error)
    }
  }

  return {
    address,
    isConnected,
    chainId,
    balance,
    provider,
    shortAddress,
    connect,
    disconnect,
    updateBalance,
    init,
    checkMetaMask,
  }
})

