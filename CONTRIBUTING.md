# Contributing

欢迎提交 issue 和 pull request。

## 本地开发

```bash
go test ./...
go test -bench=. ./...
```

## 规则贡献建议

新增规则时请同时补充：

- 规则名称
- 测试用例
- README 中的行为说明
- 误伤风险说明

脱敏库宁愿少匹配，也不要过度破坏正常日志内容。
