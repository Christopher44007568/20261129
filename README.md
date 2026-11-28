# 20261129

## 按材质合批的顺序保持渲染器

纯 Go 标准库实现（`image`、`image/png`、`math/rand`、`sort`、`testing`），
不依赖任何外部组件。包含两条渲染路径和逐像素差异校验。

### 渲染规则

- 不透明对象先绘制，逐像素写入深度；比较键为 `(深度, 稳定 ID)`，
  因此合批后的桶遍历顺序不影响结果。
- 透明对象按深度从远到近排序（深度相同时按稳定 ID），使用 straight alpha
  `over` 混合，并对已写入深度的近处遮挡物做深度剔除。
- 合批路径把透明桶切成同材质的深度有序 run，每个 run 是一次合并绘制，
  但混合顺序与逐对象路径完全一致，合批不会改变 alpha 顺序。
- 每个对象在加入场景时获得单调递增、永不复用的稳定 ID；材质迁移只移动
  该实例所在的桶，ID 与其它实例均不变。

### 文件

- `material.go`、`scene.go`：材质键、对象与稳定 ID、透明排序。
- `framebuffer.go`：浮点颜色缓冲、深度测试、alpha 混合。
- `renderer_perobject.go`：参考逐对象路径。
- `renderer_batch.go`：材质分桶、run 切分、单实例迁移。
- `diff.go`：逐像素差异图，差异像素标红。
- `stress.go`、`renderer_test.go`：随机场景与顺序/迁移测试。
- `main.go`：生成演示图像并自检。

### 运行

```sh
go test ./...
go run .
```

产物写入 `artifacts/`：

- `per_object.png` / `batched.png` / `diff.png`
- `migrated_per_object.png` / `migrated_batched.png` / `migrated_diff.png`

正常情况下两个差异图均无红色像素，程序输出 `equal=true`、
`diffPixels=0` 且随机场景 `failed=0`。
