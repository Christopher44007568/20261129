# 20261129

可调拖影（motion trail）动态图表示例，纯 Go 标准库实现，零外部依赖。

## 运行

```sh
go run ./cmd/trailchart -out artifacts/frames
```

输出三组 PNG 帧到 `artifacts/frames/<group>/frame_NN.png`，并生成
`artifacts/frames/manifest.txt` 记录每帧速度、静止标志与存活样本数：

- `low_speed/`：低速运动，尾迹短而紧凑。
- `high_speed/`：高速运动，尾迹拉长，速度感更强。
- `off/`：关闭拖影（`MaxLength=0`），只绘制主体。

每组前 20 帧运动、后 8 帧暂停，用于展示暂停后尾迹的快速收敛。

## 可调参数

命令行参数对应 `internal/trail.Config`：

- `-length`：轨迹长度（环形缓冲样本数），`0` 关闭拖影。
- `-decay`：运动时每帧强度衰减系数，取值 `(0,1]`，越小尾迹越短。
- `-rest-threshold`：静止阈值，帧间位移不超过该值即判定为暂停。
- `-rest-decay`：暂停时的衰减系数，需小于等于 `-decay`，用于快速收敛。

渲染样式（颜色、主体半径、尾迹宽度）集中在
`internal/render.DefaultStyle()`。

## 设计要点

- 环形缓冲固定容量，超出后覆盖最旧样本，避免每帧分配。
- 每个样本独立保存强度，运动时按 `Decay` 衰减，暂停时按 `RestDecay`
  衰减，强度低于阈值的样本被剔除；暂停期间不重复压入同位置样本，
  尾迹可在数帧内收敛到零。
- 渲染顺序为网格 → 尾迹 → 主体，主体带深色描边，保证任何尾迹长度下
  主体位置都不会被遮住。

## 测试

```sh
go test ./...
```

覆盖环形缓冲容量、按序读取、运动衰减、静止收敛、关闭行为、运行时改配、
主体不被遮挡以及 PNG 编解码。
