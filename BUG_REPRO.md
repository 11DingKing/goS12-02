# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

备件自动补货单上的数量算错了，请帮我修复。

备件消耗到安全库存线以下时，系统会自动生成补货单。现在生成出来的数量明显不对：缺口越大，补货数量反而越小；库存被领空、或者远低于安全库存线时，补货单上的数量会变成 0 甚至负数，采购照这个单子下单永远补不回安全库存。定期库存巡检对本来就低于安全线的备件生成的补货单，数量同样是错的。

期望行为：自动补货单的数量要能把库存补回安全库存线，并在此之上保留标准的 10 件缓冲，即数量 = 安全库存线 - 当前库存 + 10；数量必须恒为正数；消耗触发和定期巡检两条路径给出的数量一致；已有待处理补货单时不重复生成。

仓库里已有面向公开行为的测试给出了具体输入和期望数量。修复后请保证 go test ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/goS12-02
- 仓库地址：https://github.com/11DingKing/goS12-02.git
- parent SHA：d965f68c3673522e3751ec1b1e3f83097d71bbc3

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/goS12-02.git bug-repro
cd bug-repro
git checkout --detach d965f68c3673522e3751ec1b1e3f83097d71bbc3
go test ./internal/service -run "^TestReplenishmentQuantityCoversShortfallPlusBuffer$|^TestInventoryScanReplenishmentQuantity$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestReplenishmentQuantityCoversShortfallPlusBuffer$|^TestInventoryScanReplenishmentQuantity$" -count=1 -v
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer/shallow_shortage
    replenishment_quantity_test.go:55: expected replenishment quantity 11 (safety_line 3 - stock 2 + 10 buffer), got 9
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer/stock_fully_drained
    replenishment_quantity_test.go:52: replenishment quantity must be positive, got 0
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer/deep_shortage
    replenishment_quantity_test.go:52: replenishment quantity must be positive, got -13
--- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer (0.00s)
    --- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer/shallow_shortage (0.00s)
    --- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer/stock_fully_drained (0.00s)
    --- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer/deep_shortage (0.00s)
=== RUN   TestInventoryScanReplenishmentQuantity
    replenishment_quantity_test.go:80: expected replenishment quantity 33 (safety_line 25 - stock 2 + 10 buffer), got -13
--- FAIL: TestInventoryScanReplenishmentQuantity (0.00s)
FAIL
FAIL	batteryops/internal/service	0.025s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestReplenishmentQuantityCoversShortfallPlusBuffer$|^TestInventoryScanReplenishmentQuantity$" -count=1 -v
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer/shallow_shortage
    replenishment_quantity_test.go:55: expected replenishment quantity 11 (safety_line 3 - stock 2 + 10 buffer), got 9
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer/stock_fully_drained
    replenishment_quantity_test.go:52: replenishment quantity must be positive, got 0
=== RUN   TestReplenishmentQuantityCoversShortfallPlusBuffer/deep_shortage
    replenishment_quantity_test.go:52: replenishment quantity must be positive, got -13
--- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer (0.00s)
    --- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer/shallow_shortage (0.00s)
    --- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer/stock_fully_drained (0.00s)
    --- FAIL: TestReplenishmentQuantityCoversShortfallPlusBuffer/deep_shortage (0.00s)
=== RUN   TestInventoryScanReplenishmentQuantity
    replenishment_quantity_test.go:80: expected replenishment quantity 33 (safety_line 25 - stock 2 + 10 buffer), got -13
--- FAIL: TestInventoryScanReplenishmentQuantity (0.00s)
FAIL
FAIL	batteryops/internal/service	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向验证通过：go test ./internal/service -run '^TestReplenishmentQuantityCoversShortfallPlusBuffer$|^TestInventoryScanReplenishmentQuantity$' -count=1 -v
全量回归通过：go test -timeout=300s -count=1 ./...；go build ./... 与 go vet ./... 通过
linux/amd64 与 linux/arm64 两个架构均通过
消耗触发与定期巡检两条路径的数量一致且恒为正；补货单去重行为保持不变
