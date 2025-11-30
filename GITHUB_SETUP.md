# 上传到 GitHub 的步骤

代码已经准备好并提交到本地 Git 仓库。请按照以下步骤上传到 GitHub：

## 方法一：使用 GitHub 网页界面（推荐）

1. **在 GitHub 上创建新仓库**
   - 访问 https://github.com/new
   - 仓库名称：`hardhat-work`（或你喜欢的名称）
   - 选择 **Public** 或 **Private**
   - **不要** 初始化 README、.gitignore 或 license（因为我们已经有了）
   - 点击 "Create repository"

2. **推送代码到 GitHub**
   在终端中运行以下命令（将 `YOUR_USERNAME` 替换为你的 GitHub 用户名）：

   ```bash
   cd /home/edward/hardhat/hardhat-work
   git remote add origin https://github.com/YOUR_USERNAME/hardhat-work.git
   git push -u origin main
   ```

   如果提示输入用户名和密码，请使用：
   - 用户名：你的 GitHub 用户名
   - 密码：你的 GitHub Personal Access Token（不是账户密码）

## 方法二：使用 SSH（如果已配置 SSH 密钥）

1. **在 GitHub 上创建新仓库**（同上）

2. **推送代码**
   ```bash
   cd /home/edward/hardhat/hardhat-work
   git remote add origin git@github.com:YOUR_USERNAME/hardhat-work.git
   git push -u origin main
   ```

## 创建 GitHub Personal Access Token（如果需要）

如果使用 HTTPS 方式，需要创建 Personal Access Token：

1. 访问 https://github.com/settings/tokens
2. 点击 "Generate new token" -> "Generate new token (classic)"
3. 选择权限：至少勾选 `repo` 权限
4. 生成并复制 token（只显示一次，请保存好）
5. 在推送时，密码处输入这个 token

## 验证

推送成功后，访问 `https://github.com/YOUR_USERNAME/hardhat-work` 应该能看到你的代码。

