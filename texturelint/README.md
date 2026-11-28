# texturelint

纹理体检工具：定位"远景材质闪烁"的常见根因——缺 mip 链、尺寸非 2 的幂、
alpha 通道为空、色彩空间标记错误。纯 Go 标准库实现，无外部依赖。

## 用法

```sh
go build -o texturelint .
./texturelint [-out outdir] [-pad] [-json] texture.png [more...]
```

支持 PNG / JPEG。任一 ERROR 级发现都会使退出码为 1，可直接接入 CI。

## 检查项

- **size**：逐维验证 2 的幂。非 2 幂纹理在需要 POT 的采样器上无法 mipmap，
  远景只能退回基础级双线性过滤（闪烁来源）。报告给出明确回退建议：
  重导出为 2 的幂尺寸，或用 `-pad` 预览补齐到下一 2 幂尺寸后的 mip 链
  （仅作用于预览，源文件不改动）。
- **mips**：核对完整 mip 链级数（`floor(dim/2)` 直至 1x1，NPOT 同样适用）。
  自动补 mip 只读取基础级，**基础级像素保持逐位不变**（有单元测试保证）。
- **alpha**：检测空 alpha 通道——全 255（白占内存、可能误入透明渲染路径）
  或全 0（整体不可见）。
- **colorspace**：解析 PNG 的 `sRGB`/`gAMA`/`cICP` chunk 与 JPEG 的
  Exif/ICC/Adobe APP 标记；文件名形如 `*_n`/`*_normal` 的法线图若被标记
  sRGB 则报 ERROR。

## 输出

每张纹理生成：

- `out/<name>_mips/level_XX_WxH.png`：各级 mip 缩略图（level_00 为原样重编码的基础级）。
- `out/<name>_contact_sheet.png`：棋盘格背景上的全链对比图，便于发现 alpha 问题。
- `out/<name>_preview.png`：远景材质预览，红线左侧直采基础级（有走样/闪烁），
  右侧按缩小比例选取对应 mip 级（稳定）。

`-json` 输出机器可读报告。

## 测试

```sh
go test ./...
```
