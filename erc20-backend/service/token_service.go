package service

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"erc20-backend/module"
)

// TokenService 代币操作服务（用于执行 mint, transfer, burn 等操作）
type TokenService struct {
	client       *ethclient.Client
	contractAddr common.Address
	abi          abi.ABI
	config       *module.Config
}

// NewTokenService 创建代币操作服务
func NewTokenService(cfg *module.Config, client *ethclient.Client) (*TokenService, error) {
	contractAddr := common.HexToAddress(cfg.ContractAddr)
	if contractAddr == common.HexToAddress("0x0") {
		return nil, fmt.Errorf("无效的合约地址: %s", cfg.ContractAddr)
	}

	// ERC20 ABI（包含 mint, transfer, burn 等函数）
	tokenABI := `[{"constant":false,"inputs":[{"name":"to","type":"address"},{"name":"amount","type":"uint256"}],"name":"mint","outputs":[],"type":"function"},{"constant":false,"inputs":[{"name":"to","type":"address"},{"name":"amount","type":"uint256"}],"name":"transfer","outputs":[{"name":"","type":"bool"}],"type":"function"},{"constant":false,"inputs":[{"name":"amount","type":"uint256"}],"name":"burn","outputs":[],"type":"function"},{"constant":true,"inputs":[{"name":"account","type":"address"}],"name":"balanceOf","outputs":[{"name":"","type":"uint256"}],"type":"function"},{"constant":true,"inputs":[],"name":"name","outputs":[{"name":"","type":"string"}],"type":"function"},{"constant":true,"inputs":[],"name":"symbol","outputs":[{"name":"","type":"string"}],"type":"function"},{"constant":true,"inputs":[],"name":"decimals","outputs":[{"name":"","type":"uint8"}],"type":"function"},{"constant":true,"inputs":[],"name":"totalSupply","outputs":[{"name":"","type":"uint256"}],"type":"function"}]`

	parsedABI, err := abi.JSON(strings.NewReader(tokenABI))
	if err != nil {
		return nil, fmt.Errorf("解析 ABI 失败: %v", err)
	}

	return &TokenService{
		client:       client,
		contractAddr: contractAddr,
		abi:          parsedABI,
		config:       cfg,
	}, nil
}

// GetTokenInfo 获取代币信息（名称、符号、精度、总供应量）
func (s *TokenService) GetTokenInfo(ctx context.Context) (map[string]interface{}, error) {
	// 使用 eth_call 调用合约方法
	var name, symbol string
	var decimals uint8
	var totalSupply *big.Int

	// 调用 name()
	nameData, err := s.abi.Pack("name")
	if err != nil {
		return nil, fmt.Errorf("打包 name 调用失败: %v", err)
	}
	result, err := s.client.CallContract(ctx, ethereum.CallMsg{
		To:   &s.contractAddr,
		Data: nameData,
	}, nil)
	if err == nil {
		err = s.abi.UnpackIntoInterface(&name, "name", result)
		if err != nil {
			return nil, fmt.Errorf("解析 name 结果失败: %v", err)
		}
	}

	// 调用 symbol()
	symbolData, err := s.abi.Pack("symbol")
	if err != nil {
		return nil, fmt.Errorf("打包 symbol 调用失败: %v", err)
	}
	result, err = s.client.CallContract(ctx, ethereum.CallMsg{
		To:   &s.contractAddr,
		Data: symbolData,
	}, nil)
	if err == nil {
		err = s.abi.UnpackIntoInterface(&symbol, "symbol", result)
		if err != nil {
			return nil, fmt.Errorf("解析 symbol 结果失败: %v", err)
		}
	}

	// 调用 decimals()
	decimalsData, err := s.abi.Pack("decimals")
	if err != nil {
		return nil, fmt.Errorf("打包 decimals 调用失败: %v", err)
	}
	result, err = s.client.CallContract(ctx, ethereum.CallMsg{
		To:   &s.contractAddr,
		Data: decimalsData,
	}, nil)
	if err == nil {
		err = s.abi.UnpackIntoInterface(&decimals, "decimals", result)
		if err != nil {
			return nil, fmt.Errorf("解析 decimals 结果失败: %v", err)
		}
	}

	// 调用 totalSupply()
	totalSupplyData, err := s.abi.Pack("totalSupply")
	if err != nil {
		return nil, fmt.Errorf("打包 totalSupply 调用失败: %v", err)
	}
	result, err = s.client.CallContract(ctx, ethereum.CallMsg{
		To:   &s.contractAddr,
		Data: totalSupplyData,
	}, nil)
	if err == nil {
		err = s.abi.UnpackIntoInterface(&totalSupply, "totalSupply", result)
		if err != nil {
			return nil, fmt.Errorf("解析 totalSupply 结果失败: %v", err)
		}
	}

	return map[string]interface{}{
		"name":          name,
		"symbol":        symbol,
		"decimals":      decimals,
		"total_supply":  totalSupply.String(),
		"contract_addr": s.contractAddr.Hex(),
	}, nil
}

// GetBalance 获取地址的代币余额
func (s *TokenService) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	addr := common.HexToAddress(address)
	
	// 调用 balanceOf(address)
	balanceData, err := s.abi.Pack("balanceOf", addr)
	if err != nil {
		return nil, fmt.Errorf("打包 balanceOf 调用失败: %v", err)
	}
	
	result, err := s.client.CallContract(ctx, ethereum.CallMsg{
		To:   &s.contractAddr,
		Data: balanceData,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("调用 balanceOf 失败: %v", err)
	}
	
	var balance *big.Int
	err = s.abi.UnpackIntoInterface(&balance, "balanceOf", result)
	if err != nil {
		return nil, fmt.Errorf("解析 balanceOf 结果失败: %v", err)
	}

	return balance, nil
}

// PrepareTransaction 准备交易（返回交易数据，由前端签名）
// 注意：这里只返回交易数据，不实际发送交易
// 前端需要使用钱包签名并发送交易
func (s *TokenService) PrepareTransaction(ctx context.Context, functionName string, params []interface{}) (map[string]interface{}, error) {
	// 打包函数调用数据
	data, err := s.abi.Pack(functionName, params...)
	if err != nil {
		return nil, fmt.Errorf("打包交易数据失败: %v", err)
	}

	// 获取当前区块号（用于 nonce）
	blockNumber, err := s.client.BlockNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取区块号失败: %v", err)
	}

	return map[string]interface{}{
		"to":           s.contractAddr.Hex(),
		"data":         fmt.Sprintf("0x%x", data),
		"block_number": blockNumber,
		"function":     functionName,
	}, nil
}

// GetClient 获取以太坊客户端（用于其他服务）
func (s *TokenService) GetClient() *ethclient.Client {
	return s.client
}

// GetContractAddress 获取合约地址
func (s *TokenService) GetContractAddress() string {
	return s.contractAddr.Hex()
}

// GetOwner 获取合约所有者地址
func (s *TokenService) GetOwner(ctx context.Context) (string, error) {
	// owner() 函数 ABI
	ownerABI := `[{"constant":true,"inputs":[],"name":"owner","outputs":[{"name":"","type":"address"}],"type":"function"}]`
	parsedABI, err := abi.JSON(strings.NewReader(ownerABI))
	if err != nil {
		return "", fmt.Errorf("解析 owner ABI 失败: %v", err)
	}

	ownerData, err := parsedABI.Pack("owner")
	if err != nil {
		return "", fmt.Errorf("打包 owner 调用失败: %v", err)
	}

	result, err := s.client.CallContract(ctx, ethereum.CallMsg{
		To:   &s.contractAddr,
		Data: ownerData,
	}, nil)
	if err != nil {
		return "", fmt.Errorf("调用 owner 失败: %v", err)
	}

	var ownerAddr common.Address
	err = parsedABI.UnpackIntoInterface(&ownerAddr, "owner", result)
	if err != nil {
		return "", fmt.Errorf("解析 owner 结果失败: %v", err)
	}

	return ownerAddr.Hex(), nil
}

