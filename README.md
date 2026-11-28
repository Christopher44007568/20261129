# 阴影投射者独立 LOD 演示

纯 Go 标准库实现的软件光栅化场景。树木与杆件从主视图 LOD 切换后，阴影 Pass 不再复用主视图高模，
而是按更激进的距离阈值选择独立的阴影 LOD，并保持树根/杆脚的接收面接触。

## 运行

```sh
go run .
go test ./...
```

默认输出到 `artifacts/`：

- `view_before.png` / `view_after.png`：前后主视图
- `shadow_before.png` / `shadow_after.png`：前后阴影深度图
- `report.md`：成本对比、LOD 分布与校验结果
- `cost_report.json`：逐项成本及每对象校验数据

可选参数：`-width`、`-height`、`-ss`、`-shadow`、`-out`。

## 实现要点

- **独立阴影 LOD**：主视图阈值 `24/43/67`，阴影阈值 `7/13/35`。
  远树阴影退化为一张面向光照方向的程序化单卡，杆件退化为贴根直立代理。
- **空隙保持**：主视图与阴影图共用 `DappleMask`；alpha-test 丢弃透明片元，
  远处树冠不会变成实心轮廓。128×128 采样要求每棵树保留至少 28% 空隙。
- **接触根**：每个阴影投射网格把最低顶点重新钉到 `TerrainHeight`，
  杆脚和树根不会因代理简化而悬浮。
- **接收面贴合**：主视图的地面片元沿地形法线抬升 `0.014` 后查询阴影深度，
  配合 3×3 PCF 与深度偏置，避免阴影脱开接触点或产生地表自阴影。
- **成本统计**：阴影 Pass 和主视图分别统计 draw call、三角形、顶点变换、
  光栅/写入片段、alpha 丢弃与深度失败；报告给出独立阴影成本与全帧成本。

## 文件

- `scene.go` / `meshes.go`：场景、地形、树/杆多级网格
- `cards.go`：alpha 单卡与 `DappleMask`
- `plan.go`：主视图/阴影 LOD 计划、贴根与接触检查
- `shadow.go` / `shadow_render.go`：正交阴影相机、深度图和可视化
- `view_render.go` / `shading.go`：主视图光栅化、PCF 阴影与材质着色
- `report.go` / `main.go`：成本采集、JSON/Markdown 报告与产物写出
