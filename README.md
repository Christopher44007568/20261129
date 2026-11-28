# Temporal Occlusion Audit

一个仅使用 Go 标准库实现的遮挡查询时序审计器。它模拟相机离开再返回、旧查询结果仍在 TTL 内、场景中出现新物体等情况，并分别执行安全策略与遗留历史策略。

## 运行

```bash
go run . -out artifacts
go test ./...
```

程序会生成：

- `artifacts/report.json`：逐帧相机、场景版本、候选、通过、剔除、过时、新物体、完成查询及误剔除归因。
- `artifacts/candidates.png`：当前帧全部候选视野框。
- `artifacts/passed.png`：保守策略实际通过的物体。
- `artifacts/naive_empty_box.png`：遗留历史结果造成的空框。
- `artifacts/false_culled.png`：错误剔除对象及其对象 ID。
- `artifacts/new_object_frame.png`：新物体首帧显示，查询仍在飞行中。
- `artifacts/final.png`：安全策略的最终渲染图。
- `artifacts/occlusion_dashboard.png`：状态时间线和按对象 ID 的错误归因面板。

## 查询语义

- 查询在发起帧后固定延迟 3 帧可用。
- 每条结果携带发起时的相机姿态和场景版本，不能只按对象 ID 复用。
- 结果过期、姿态变化或场景版本变化都会标记为 `stale`。
- `pending`、无结果和 `stale` 对象一律保守绘制；只有同姿态、同场景版本的新鲜结果才能进入通过/剔除决策。
- 新出现对象没有历史结果时立即绘制，状态为 `pass_new_object`。
- 误剔除计数按对象 ID 汇总，并记录具体帧号；示例中遗留策略为 `OBJ-02` 在 15、16、17 帧共 3 次误剔除，安全策略为 0 次。

所有图形、字体和 PNG 编码均由 `image`、`image/color`、`image/png` 等标准库完成，无第三方依赖。
