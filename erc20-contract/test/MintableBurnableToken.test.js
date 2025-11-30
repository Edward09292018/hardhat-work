const { expect } = require("chai");
const { ethers } = require("hardhat");

describe("MintableBurnableToken", function () {
  let token;
  let owner;
  let user1;
  let user2;

  beforeEach(async function () {
    [owner, user1, user2] = await ethers.getSigners();

    const Token = await ethers.getContractFactory("MintableBurnableToken");
    token = await Token.deploy("My Token", "MTK", owner.address);
    await token.waitForDeployment();
  });

  describe("部署", function () {
    it("应该正确设置名称和符号", async function () {
      expect(await token.name()).to.equal("My Token");
      expect(await token.symbol()).to.equal("MTK");
    });

    it("应该给所有者初始铸造 1000 个代币", async function () {
      const balance = await token.balanceOf(owner.address);
      expect(balance).to.equal(ethers.parseUnits("1000", 18));
    });
  });

  describe("Mint 功能", function () {
    it("所有者应该能够铸造代币", async function () {
      const amount = ethers.parseUnits("100", 18);
      await expect(token.mint(user1.address, amount))
        .to.emit(token, "Transfer")
        .withArgs(ethers.ZeroAddress, user1.address, amount);

      const balance = await token.balanceOf(user1.address);
      expect(balance).to.equal(amount);
    });

    it("非所有者不应该能够铸造代币", async function () {
      const amount = ethers.parseUnits("100", 18);
      await expect(
        token.connect(user1).mint(user2.address, amount)
      ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount");
    });
  });

  describe("Burn 功能", function () {
    beforeEach(async function () {
      // 先给 user1 铸造一些代币
      await token.mint(user1.address, ethers.parseUnits("100", 18));
    });

    it("用户应该能够销毁自己的代币", async function () {
      const amount = ethers.parseUnits("50", 18);
      await expect(token.connect(user1).burn(amount))
        .to.emit(token, "Transfer")
        .withArgs(user1.address, ethers.ZeroAddress, amount);

      const balance = await token.balanceOf(user1.address);
      expect(balance).to.equal(ethers.parseUnits("50", 18));
    });

    it("不应该能够销毁超过余额的代币", async function () {
      const amount = ethers.parseUnits("200", 18);
      await expect(
        token.connect(user1).burn(amount)
      ).to.be.revertedWithCustomError(token, "ERC20InsufficientBalance");
    });
  });

  describe("Transfer 功能", function () {
    beforeEach(async function () {
      // 先给 user1 铸造一些代币
      await token.mint(user1.address, ethers.parseUnits("100", 18));
    });

    it("应该能够转移代币", async function () {
      const amount = ethers.parseUnits("50", 18);
      await expect(token.connect(user1).transfer(user2.address, amount))
        .to.emit(token, "Transfer")
        .withArgs(user1.address, user2.address, amount);

      const balance1 = await token.balanceOf(user1.address);
      const balance2 = await token.balanceOf(user2.address);
      expect(balance1).to.equal(ethers.parseUnits("50", 18));
      expect(balance2).to.equal(amount);
    });
  });
});

