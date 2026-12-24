# 基于区块链的信阳毛尖茶叶全生命周期溯源系统（复现版）

GitHub 仓库：https://github.com/chspring1/TeaTraceSystem

按毕业论文《基于区块链的信阳毛尖茶叶全生命周期溯源系统的设计与实现》的设计复现的可运行系统，技术栈与论文一致：**Go 后端 + Solidity 智能合约 + 关系型数据库 + 本地 4 节点联盟链**，覆盖茶园源头管控、全流程溯源录入、SHA-256 数字指纹上链、二维码扫码真伪核验、防篡改预警与后台管理。

## 快速启动

方式一（推荐，无需安装任何数据库或链节点）：双击 `start.bat`，浏览器打开 **http://127.0.0.1:8080**

方式二（命令行）：
```bash
cd D:\TeaTraceSystem
CGO_ENABLED=0 go build -o bin/teatrace.exe ./cmd/server
bin/teatrace.exe
```

演示账号（密码均为 `123456`）：

| 账号 | 角色 | 主要权限 |
| --- | --- | --- |
| admin | 系统管理员（只读） | 查看统计、用户、异常预警与审核记录；**无权修改任何业务数据** |
| farmer1 | 茶农 | 茶园提交、批次创建、种植农事录入、上链、审核 |
| processor1 | 加工商户 | 加工炒制数据录入、上链、审核 |
| logistics1 | 物流经销商 | 仓储物流与销售数据录入、上链、审核 |
| consumer1 | 消费者 | 真伪核验、茶园资质审核、提交溯源审核意见；不可修改数据 |

**自助注册**：登录页切换「注册新账号」，可自行注册茶农 / 加工商户 / 物流人员 / 消费者并自动登录；管理员为内置只读账号，不可自助注册。

**审核权与修改权分离**：所有已登录用户（含消费者）均可审核茶园地块与提交溯源审核意见，消费者扫码页支持免登录审核；管理员仅能只读监督，无数据写入或篡改权限。

首次启动会自动建表、初始化 4 节点联盟链账本，并预置 2 个已上链批次、1 个待审核地块和 2 个演示二维码。

## 目录结构

```
D:\TeaTraceSystem
├─ cmd/server/main.go          程序入口
├─ internal/db/                论文 5.2 的 7 张数据表 + tea_audit 审核记录表
├─ internal/chain/             4 节点本地联盟链（哈希链式 + 3/4 多数共识）
├─ internal/service/           业务逻辑：编码生成、权限、哈希、上链、核验、演示数据
├─ internal/api/               Gin HTTP 接口与二维码生成
├─ contracts/TeaTraceHash.sol  论文 6.3.2 Solidity 合约（含编译产物 ABI/字节码）
├─ sql/schema.sql              MySQL 8.0 建表脚本
├─ web/                        前端工作台与消费者扫码溯源页
├─ scripts/compile_contract.js solc 编译脚本（node 执行）
└─ data/                       SQLite 数据库与联盟链账本（运行时生成）
```

## 复现论文 7.1.2 的 5 个测试用例

1. **茶园审核与编码生成**：`farmer1` 在「茶园源头管控」提交地块 → 自动生成 `XY-LAND-…` 编码；任意用户（含 `consumer1`）审核通过后产地字段锁定，不可重复审核。
2. **全环节数据录入完整性**：`farmer1` 创建批次后，依次用 `farmer1`（种植）、`processor1`（加工）、`logistics1`（仓储物流与销售）在「全流程数据录入」填写并保存；越权角色和管理员录入会被后端拦截。
3. **上链存证与重复上链拦截**：在「茶叶批次与上链」点击「上链存证」→ 生成 SHA-256 指纹并写入联盟链新区块；再次点击返回「该批次已上链」。
4. **扫码核验与哈希比对**：点击批次列表中的「打开扫码页」，或扫描二维码图片 → 展示全生命周期信息及「数据真实有效，未被篡改」绿色结果，并可在页面提交消费者审核意见。
5. **防篡改预警**：直接修改数据库原始字段而不更新链上哈希 → 再次扫码核验，页面显示红色「数据异常，存在篡改伪造风险」与哈希不一致提示（自动化测试覆盖，前端不再提供管理员篡改入口）。
6. **自助注册与集体审核**：自助注册消费者账号 → 提交审核意见 → 管理员尝试写入业务数据被拒绝。

自动化验证：`CGO_ENABLED=0 go test -v ./...`（6 个用例全部通过）。

## 多角色测试数据与权限矩阵验证

```bash
python scripts/gen_test_data.py http://127.0.0.1:8080
```

脚本通过真实 HTTP API 自助注册并登录 6 类角色（`admin`、`td_farmer`、`td_farmer2`、`td_processor`、`td_logistics`、`td_consumer`，密码均 `123456`），生成多产区地块、集体审核、茶叶批次、三环节录入、上链存证与消费者审核意见，并执行 **97 项角色 × 操作权限断言**（全部通过后写入 `test_report.md`，含权限矩阵表）。重复执行会追加新一批测试数据。

## 切换 MySQL 8.0 与真实链部署

- **MySQL 8.0**：先执行 `sql/schema.sql` 建库，再启动：
  ```bash
  set DB_DRIVER=mysql
  set MYSQL_DSN=root:你的密码@tcp(127.0.0.1:3306)/teatrace?charset=utf8mb4&parseTime=True&loc=Local
  bin\teatrace.exe
  ```
- **部署 Solidity 合约**：`contracts/TeaTraceHash.compiled.json` 含 `solc 0.8.20` 编译出的 ABI 与字节码，可直接在 Remix IDE 部署到 Ganache / FISCO BCOS / 本地 Geth 联盟链；修改合约源码后运行 `node scripts/compile_contract.js` 重新编译。当前默认使用本地 4 节点联盟链模拟器，接口语义与合约的 `saveHash` / `getHash` 完全一致。

## 与论文描述的差异说明

- 为便于零配置复现，默认使用嵌入式 SQLite 文件库，表结构与 `sql/schema.sql`（论文 MySQL 7 张表）完全一致；设置环境变量即可切换 MySQL。
- 论文未给出真实联盟链框架与节点程序，本实现用本地 4 节点哈希链式账本模拟 PBFT 式 3/4 多数共识与不可篡改存证，并提供可部署的真实 Solidity 合约。
- 论文 6.1.2、6.2.2、6.3.3、6.4.2 的 Go 源码存在行首字符缺失与错位，本实现按论文逻辑重新编写为可编译代码。
