#!/bin/bash

# 上传到 GitHub 的便捷脚本
# 使用方法: ./push-to-github.sh YOUR_GITHUB_USERNAME REPO_NAME

if [ -z "$1" ] || [ -z "$2" ]; then
    echo "使用方法: $0 <GitHub用户名> <仓库名称>"
    echo "示例: $0 edward hardhat-work"
    exit 1
fi

GITHUB_USER=$1
REPO_NAME=$2

echo "准备推送代码到 GitHub..."
echo "仓库地址: https://github.com/${GITHUB_USER}/${REPO_NAME}"

# 检查是否已有远程仓库
if git remote | grep -q "^origin$"; then
    echo "警告: 已存在 origin 远程仓库"
    read -p "是否要更新 origin URL? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        git remote set-url origin https://github.com/${GITHUB_USER}/${REPO_NAME}.git
    else
        echo "取消操作"
        exit 1
    fi
else
    git remote add origin https://github.com/${GITHUB_USER}/${REPO_NAME}.git
fi

echo ""
echo "请确保已经在 GitHub 上创建了仓库: ${REPO_NAME}"
echo "如果还没有创建，请访问: https://github.com/new"
echo ""
read -p "按 Enter 继续推送，或 Ctrl+C 取消..."

git push -u origin main

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ 成功推送到 GitHub!"
    echo "访问: https://github.com/${GITHUB_USER}/${REPO_NAME}"
else
    echo ""
    echo "❌ 推送失败"
    echo "请检查:"
    echo "1. 是否已在 GitHub 上创建仓库"
    echo "2. 用户名和仓库名是否正确"
    echo "3. 是否已配置 GitHub 认证（Personal Access Token 或 SSH 密钥）"
fi

