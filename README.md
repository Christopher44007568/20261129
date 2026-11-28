# OBJ Winding Lab

一个仅使用 Go 标准库实现的 Wavefront OBJ 几何审计与修复工具。它检查三角面绕序、顶点法线方向和 UV 岛手性，并在浏览器中并排渲染：

- **Original**：按文件原始绕序渲染，可开启背面剔除直接看到错误面。
- **Corrected**：拓扑修复后的模型。
- **Fault map**：按绕序、法线、UV、退化面着色的错误面分布。

修复后的模型可直接下载为规范化的三角 OBJ。

## 运行

需要 Go 1.22 或更高版本，不需要安装任何第三方包、Node 组件或图形库。

```bash
# 使用内置缺陷模型启动工作台
go run .

# 打开自己的模型
go run . path/to/model.obj
go run . -input path/to/model.obj -addr 127.0.0.1:8080
```

浏览器访问 `http://127.0.0.1:8080`。可以拖放、上传或直接旋转三个视图。

无界面分析：

```bash
# 输出摘要并写出修复模型
go run . -input model.obj -no-serve -corrected model-fixed.obj

# 输出 JSON 审计报告（stdout 只包含 JSON）
go run . -input model.obj -json > report.json

# 同时写出报告和修复模型
go run . -input model.obj -no-serve \
  -corrected model-fixed.obj -report report.json
```

常用参数：

| 参数 | 说明 |
| --- | --- |
| `-addr` | HTTP 监听地址，默认 `127.0.0.1:8080` |
| `-input` | 输入 OBJ；也支持位置参数 |
| `-serve=false` / `-no-serve` | 不启动 HTTP |
| `-json` | 将完整审计报告写到 stdout，并自动退出 |
| `-report` | 将审计报告写入文件 |
| `-corrected` | 将修复后的 OBJ 写入文件 |

## 检查与修复规则

### 1. 三角面绕序

解析多边形面后按扇形三角化。对所有共享位置边的三角形建立方向约束：

- 相邻三角形经过同一条边时必须使用相反方向，否则其中一个三角形需要翻转。
- 每个连通分量通过广度优先遍历得到相对翻转关系。
- 分量有两个全局方向。闭合网格优先选择正有符号体积（外法线）；开放网格优先与现有顶点法线保持一致，否则保留多数原始方向。
- 只翻转拓扑要求的三角形，已经正确的面不会被无故翻转。

对非可定向或非流形连接会给出警告，并采用影响最小的尽力修复。

### 2. 顶点法线

绕序修复后，逐个角检查 `dot(faceNormal, vertexNormal)`：

- 某个法线索引在全部使用处都反向时，直接翻转该法线。
- 同一个法线索引在不同面中正反混用时，不破坏共享平滑组，只为反向角追加局部修正法线。
- 闭合模型的外绕序优先于错误的内向法线数组，因此不会为了迎合坏法线而翻转整个正常模型。

### 3. UV 方向与镜像岛

UV 检查以岛为单位：

- 通过共享 UV 边连接三角形，建立 UV 岛。
- 统计岛内 UV 有符号面积，判断整体是逆时针还是顺时针。
- **整岛为顺时针是合法镜像岛，会保留其手性和负面积。**
- 岛内只有少数面与主导手性相反时，才交换该面的两个 UV 角，修复纹理倒置；不会把镜像岛整体“修正”成正面积。
- 无完整 UV 的面不参与 UV 岛判断，但仍检查绕序和法线。

### 4. 退化面

面积接近零的三角形被标记为 `degenerate`，在 Fault map 中单独着色。程序不会凭空重构其拓扑，以免破坏原始语义。

## 输出

修复 OBJ 会保留对象、组、材质名和平滑组，输出规范化三角面：

```obj
# OBJ geometry audited and written by objcheck
v ...
vt ...
vn ...
o ...
usemtl ...
f v/vt/vn ...
```

JSON 报告包含：

- `stats`：顶点、面、三角形、各类错误和修复数量、UV 岛统计。
- `uvIslands`：每个 UV 岛的三角形数、有符号面积、手性、镜像/混合状态和修复数。
- `triangles`：每个三角形修复前后的角引用及问题类型。
- `view`：供画布使用的索引网格和问题面位掩码。
- `correctedObj`：修复后的 OBJ 文本。

## HTTP API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/api/demo` | 内置缺陷环面 OBJ |
| `POST` | `/api/analyze` | 请求体为 OBJ，返回 JSON 报告 |
| `POST` | `/api/corrected` | 请求体为 OBJ，直接返回修复模型 |
| `GET` | `/api/health` | 健康检查 |

上传支持原始 `text/plain` / `application/octet-stream` 请求体，也支持字段名为 `file` 或 `model` 的 multipart 表单。单次请求上限为 64 MiB。

## 开发

```bash
go test ./...
go vet ./...
go build .
```

目录：

```text
.
├── main.go                  CLI、文件导出、HTTP 服务
├── internal/obj/            OBJ 解析、三角化、审计、修复、写出
├── internal/server/         API、内置示例、视图数据
└── internal/server/web/     无外部依赖的 HTML/CSS/Canvas 前端
```

## 限制

- 使用扇形三角化，极端凹多边形可能需要先自行三角化。
- 不加载 `.mtl`、贴图文件或 PBR 材质；UV 检查针对参数化与岛手性，而不是采样贴图像素。
- 几何退化和不可定向表面会报告，但不会进行网格重建。
