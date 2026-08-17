# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

火情在五分钟 SLA 截止时刻仍未确认时，系统没有将其视为逾期，必须等到下一次时钟推进后才升级。请修复，使未处理事故在截止时刻到达时立即进入逾期判定，同时保持截止前和已处理事故的行为。

## 含 Bug 版本

- 仓库：vance1028/northglass-07
- 仓库地址：https://github.com/vance1028/northglass-07.git
- parent SHA：073b90ac4345d9a8585070886c96a9372c3028ec

## 复现步骤

```bash
git clone -- https://github.com/vance1028/northglass-07.git bug-repro
cd bug-repro
git checkout --detach 073b90ac4345d9a8585070886c96a9372c3028ec
go test ./internal/domain -run TestIncidentIsOverdueAtDeadline -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/domain -run TestIncidentIsOverdueAtDeadline -count=1 -v
=== RUN   TestIncidentIsOverdueAtDeadline
    incident_test.go:16: unacknowledged incident should be overdue when its SLA deadline is reached
--- FAIL: TestIncidentIsOverdueAtDeadline (0.00s)
FAIL
FAIL	patrolstation/internal/domain	0.001s
FAIL

```

stderr：

```text
warning: internal/domain/incident_test.go has type 100755, expected 100644
warning: internal/domain/incident_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/domain -run TestIncidentIsOverdueAtDeadline -count=1 -v
=== RUN   TestIncidentIsOverdueAtDeadline
    incident_test.go:16: unacknowledged incident should be overdue when its SLA deadline is reached
--- FAIL: TestIncidentIsOverdueAtDeadline (0.00s)
FAIL
FAIL	patrolstation/internal/domain	0.099s
FAIL

```

stderr：

```text
warning: internal/domain/incident_test.go has type 100755, expected 100644
warning: internal/domain/incident_test.go has type 100755, expected 100644

```

## 通过条件

定向测试证明截止前不逾期、截止时刻立即逾期；internal/domain、全量测试、构建和 vet 全部通过。
