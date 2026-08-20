# Bug

发布确认丢失后重跑事务并使用新事件键，外部收到重复事件且审计重复。

# Trigger

执行 move-42，publisher 第一次已投递但返回 acknowledgement lost，随后重试。

# Error

publisher retry reran the transaction: begins=2 commits=1; external system received 2 transfer events; audit retained contradictory states: [completed completed]

