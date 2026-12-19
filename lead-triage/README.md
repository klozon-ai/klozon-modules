# 线索复核顺序

使用单独授权的 triage:assess，运行 `klz run lead-triage.assess -p consent=true -p requestedDemo=true -p requestedQuote=false -p hasTimeline=true`。输入仅限已获授权的匿名布尔信号。缺少同意时返回 hold。报价或演示需求与时间表同时具备时建议优先复核。规则可直接修改。输出只供人工复核，不构成联系许可，不保存个人信息，不触发外联。
