# Windows 图标资源（本地 `go build` 用）

`go build` 产出的 exe 不带 Windows 图标资源（只有 `go tool mygo build` 会嵌入），
所以把应用固定到任务栏后，快捷方式没有图标可显示。这里放一份从
`resources/icon.png` 生成的图标资源，本地构建时链接进 exe。

| 文件 | 说明 |
| --- | --- |
| `icon.ico` | 由 `resources/icon.png` 缩放出的多尺寸图标（16–256） |
| `rsrc_windows_amd64.syso`、`rsrc_windows_arm64.syso` | `rsrc` 生成的 COFF 资源对象（仅图标） |

`scripts/build-local.ps1` 和设置里的「同步并重新编译」会把当前架构的 `.syso`
复制到仓库根目录（`rsrc_windows_<arch>.syso`，已 gitignore），`go build` 会自动把它
链接进 exe。

注意：

- 仓库根目录存在 `rsrc_windows_*.syso` 时，`go tool mygo build` 会把它当作
  「应用自带的 Windows 资源」而跳过自己生成的 manifest / 版本资源。发布构建请用
  `scripts/build-windows.ps1`（它从 `git archive` 构建，不包含这个文件），
  或先删掉根目录的 `.syso`。
- 该资源只含图标，不含 manifest 与版本信息；本地自编译仍是开发版（不触发官方自动更新）。

## 重新生成

```powershell
# 1) icon.ico（需要 Python + Pillow）
python -c "from PIL import Image; Image.open('resources/icon.png').convert('RGBA').save('scripts/winres/icon.ico', format='ICO', sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])"
# 2) .syso（rsrc: go install github.com/akavel/rsrc@latest）
rsrc -arch amd64 -ico scripts/winres/icon.ico -o scripts/winres/rsrc_windows_amd64.syso
rsrc -arch arm64 -ico scripts/winres/icon.ico -o scripts/winres/rsrc_windows_arm64.syso
```
