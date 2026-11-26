# snippets-view

[English](README.md)

一个终端 snippet 管理器。文本 snippet 和它们的分组都放在 `~/.config/snippets-view/`，选中的 snippet 会被输入到终端 pane 里。它可以运行在 Otty 的详情面板里，也可以作为 Herdr 插件 pane，或者作为 Rex、Tern 里的一个 pane 运行。二进制是 `~/.local/bin/snippets-view`。它以前叫 `otty-snippets-view`，仓库也是；GitHub 会把旧地址转到新地址。

## 安装

一行命令装上最新 release，并注册成详情面板的视图。以后再跑同一行就是更新：

```sh
curl -fsSL https://raw.githubusercontent.com/elonnzhang/snippets-view/main/install.sh | sh
```

脚本会把二进制放到 `~/.local/bin/snippets-view`。装了 Otty 时，它还会把 `details-view` 写进 `~/.config/otty/config.toml`（保留原来的 `--lang`），reload 配置，并停掉正在运行的旧视图，下次按 ⌘⇧R 打开就是新版；没装 Otty 时只安装二进制。旧二进制留作 `~/.config/snippets-view/snippets-view.bak`，装上的 tag 记在 `~/.config/snippets-view/.version` 里；如果已经是这个版本就直接跳过。它不会替你打开 `ipc-allow-send-keys`，只在你没开时提醒一句。`details-view` 是列表，一行一个视图；脚本只改写 snippets 这一项（没有就加在末尾），其余视图原样写回。

| 参数 | 说明 |
| --- | --- |
| `--check` | 只打印已装版本和最新版本 |
| `--dir <path>` | 二进制放在哪里，默认 `~/.local/bin` |
| `--version <tag>` | 装指定 release，而不是最新 |
| `--from <binary>` | 装本地构建，不下载；`--from dev` 直接构建当前源码目录 |
| `--force` | 同版本也重装（管道方式用 `FORCE=1 sh`） |
| `--no-config` | 只放二进制，不动 Otty 配置（没装 Otty 时默认如此） |
| `--no-restart` | 不动正在运行的视图（它会继续用旧版本，直到重开面板） |
| `--config-file <p>` | 读写指定的配置文件，而不是 Otty 自己的 |

`| sh` 之后的参数要写成 `sh -s --`，例如 `curl -fsSL …/install.sh | sh -s -- --check`。

最新 tag 从 `releases/latest` 的跳转地址里取，所以既不需要 `gh` 也不需要 GitHub token，也不会撞 API 限流。

装了 Go 也可以直接 `go install`。它只构建本机架构（不是通用版），也不会改 Otty 配置：

```sh
GOBIN=~/.local/bin go install github.com/elonnzhang/snippets-view@latest
```

`snippets-view --version` 能看到它是从哪个版本构建的。用 `init` 注册到 Otty：

```sh
snippets-view init            # 添加或更新 snippets 这一项，然后让 Otty reload
snippets-view init --reset    # 再删掉它
```

`init` 把这一项的 command 指向当前运行的这个二进制，保留这一项的其他字段和 `--lang`。和安装脚本一样，它在 `details-view` 列表里只动 snippets 这一项（`id="snippets"`，或 command 运行的是 `snippets-view` 或 `otty-snippets-view`），其余视图不变。之后重开面板（按两次 ⌘⇧R）。

| 参数 | 说明 |
| --- | --- |
| `--lang en\|cn` | 视图 command 用的语言（默认沿用原来的，没有就是英文） |
| `--print` | 打印将要写入的 `details-view` 列表（一行一个视图）后退出 |
| `--reset` | 删除 snippets 这一项，而不是写入 |
| `--config-file <p>` | 改这个配置文件而不是 Otty 自己的（不 reload） |
| `--no-reload` | 不让正在运行的 Otty reload 配置 |

在源码目录里用 `./release.sh` 走开发流程：vet、测试，然后构建并安装当前工作区（即 `sh install.sh --from dev`）；`--fast` 跳过 vet/测试，`--zip` 顺带打 release 用的 zip。单独跑 `sh install.sh --from dev` 就是去掉这两项检查的同一条路，而且面板开着也能用——每次安装的 command 都会变，Otty 因此会启动新构建。Herdr 插件不用管，它的 `run.sh` 发现有更新的 `.go` 文件时会自己重建。

Otty 重载配置不会重启正在运行的视图，所以脚本每次都会改写 command 并停掉旧进程：面板开着时会直接换成新构建，否则重开面板（按两次 ⌘⇧R）即可用上。

在 Otty 里把 snippet 发送到 pane 需要配置 `ipc-allow-send-keys = true`。没开的话，执行/填入会提示"被拒绝 (检查 ipc-allow-send-keys)"。

### 从 otty-snippets-view 迁移

旧版本把二进制、`groups.json` 和 `trash/` 放在 `~/.config/otty/views/otty-snippets-view/`，snippet 用的是 Otty 的 `~/.config/otty/recipes`。snippets-view 第一次启动时（以及运行 install.sh 时），会把 `groups.json` 和 `trash/` 移到 `~/.config/snippets-view/`，并把 Otty 的文本 snippet 一次性复制到 `~/.config/snippets-view/recipes/`。文件名保持不变，所以分组归属仍然对得上。新目录里已有的东西不会被覆盖；trash 里同名但内容不同的文件留在原处，并会提示出来。`snippets-view migrate` 可以手动执行同样的步骤。不管 Otty 还在不在都会迁移，所以从 Otty 换到 Rex、Tern 或 Herdr 时，snippet 和分组都会保留：所有宿主读的都是 `~/.config/snippets-view`。如果 install.sh 同时改写了 Otty 的 `details-view`，并且旧目录里只剩旧二进制和安装记录，它会把旧目录移到废纸篓；没有 Otty（或者用了 `--no-config`）时旧目录保留，因为 Otty 可能还在运行里面的二进制。

从此两边的 snippet 目录是分开的：在这里新增的 snippet 不会再出现在 Otty 的 Recipes 设置和命令面板里，Otty 自己的 recipe 也不会再被读取。

## 参数

| 参数 | 说明 |
| --- | --- |
| `--lang en\|cn` | 界面语言，默认英文。也可写 `--lang=cn`，`zh`、`zh-CN`、`中文` 同样认 |
| `--version` | 打印构建版本后退出（`go install` 装的也能看） |
| `SNIPPETS_LANG` | 作用同 `--lang`，命令行参数优先 |
| `SNIPPETS_HOME` | `groups.json`、`trash/` 和 `recipes/` 所在目录，默认 `~/.config/snippets-view`。设置后不再从旧目录迁移 |
| `SNIPPETS_RECIPES_DIR` | snippet 目录，默认 `$SNIPPETS_HOME/recipes`。旧名字 `OTTY_RECIPES_DIR` 仍然有效。设置任一个后不再从 Otty 的 recipe 复制 |

要中文界面，把 command 写成 `command="~/.local/bin/snippets-view --lang cn"`（写完整路径）。

## 界面

从上到下：

1. Tab 栏：「列表」是平铺的，每行带组名；「分组」按组成树，可折叠，用来管理分组。按 Tab、`1`/`2` 或鼠标点击切换。
2. Snippet 列表。
3. 详情区：显示名称、alias、所属组，以及带语法高亮的完整内容。语言自动识别，认不出就按 shell 处理。用鼠标拖上边框（`── 详情 ═══ ──`）调高度，`+` / `-` 也行。
4. 快捷键提示，两行：键在上，说明在正下方。状态消息显示在提示区上面那一行，键始终可见。

当前 Tab 和详情区高度会保存在 `groups.json`。

## 快捷键

| 键 | 作用 |
| --- | --- |
| `⏎` / 双击 | 在聚焦的 pane 里执行（在组上是折叠） |
| `o` | 只填入，不执行 |
| 右键 | 右键菜单：snippet 上是填入 / 编辑 / 移动 / 删除 / 新建；分组上是新建子分组 / 重命名 / 移动 / 删除；空白处是新建分组 / snippet |
| `y` | 复制到剪贴板 |
| `a` | 新建 snippet（在「分组」里会建到当前组） |
| `e` | 编辑 snippet；在组上是重命名 |
| `m` | 用菜单移到某个组；在分组上是把分组移到别的组下 |
| `c` | 设置选中 snippet 或分组的颜色（`1`–`6` 选色，`0` 清除），右键菜单里也有 |
| `M` | 在选中的分组下新建子分组 |
| 拖动 | 把 snippet 拖到组上（「分组」里可用） |
| `d` / `x` / `Delete` | 弹确认框后删除（`y` 删除，其他键取消），文件移入 `trash/` |
| `n` / `r` | 新建分组 / 重命名分组 |
| `[` / `]` | 调整分组顺序 |
| `/` | 搜索，`Esc` 清除 |
| `R` / `⌃R` | 从磁盘重新加载 |
| `↑↓` `jk` `PgUp/PgDn` `g/G` `←→` | 移动；左右键也能折叠、展开 |
| 点空白处 | 取消选中（详情区随之清空） |
| 点快捷键 | 执行对应的操作 |

没选中时按 `↓` 选中第一行，按 `↑` 选中最后一行。

新建/重命名分组、新建/编辑 snippet、删除确认都在屏幕中间弹一个框，列表和详情仍在四周可见。点框外面取消，但底部的快捷键提示不算「外面」，点它就执行对应的键（`⌃S` 保存、`⏎` 确认、`Esc` 取消）；名字不合法时框不关，原因显示在框里。

表单里：`Tab` / `⇧Tab` 切换字段，`⌃S` 保存，`Esc` 取消。alias 必填，不能有空格。内容很长时框最多长到屏幕的三分之二，剩下的在框里滚动（`↑`/`↓` 提示还有多少，滚轮可翻），光标始终跟着走。名称、alias 和内容区都能直接用鼠标点：点在哪个字符上，光标就落在那里，接着打字从那里开始。

snippet 内容里的占位符：`{{clipboard}}` `{{date}}` `{{time}}`。`{{cursor}}` 只在 Otty 自己的展开器里有用，这里会被去掉。

## 分组规则

- 名称写成 `[组名]-名字` 会自动归入这个组。组不存在就自动新建，匹配不区分大小写。在组里显示时只显示 `名字`。
- 手动移动会覆盖前缀分组。移回前缀对应的组时，手动设置自动取消。
- 删除分组后，组里的 snippet 回到未分组，不会因为名称前缀又把组建回来。
- 重命名分组时，靠前缀归进来的成员仍然留在组里。
- 「未分组」只是显示名，中英文下都不能用这个名字建组。

### 多级分组

- 分组是一棵树。选中分组按 `M` 在它下面新建子分组，按 `m` 把它移到别的分组下（或移回顶层）。在「分组」tab 里也可以把一个分组标题拖到另一个分组上。
- 分组不能移到自己或自己的子分组下面。
- 折叠一个分组时，它的子分组和子分组里的 snippet 一起收起。
- `[` / `]` 只在该分组的同级之间调整顺序。
- 删除分组会连同它的子分组一起删除，里面的 snippet 都回到未分组。

## Herdr 插件

同一个二进制也可以作为 Herdr 的插件面板运行，把 snippet 显示在你正在用的窗格旁边。先安装一次插件（安装时需要 Go，清单里会执行构建）：

```sh
herdr plugin install elonnzhang/snippets-view/plugins/herdr
```

然后在 `~/.config/herdr/config.toml` 里绑定快捷键：

```toml
[[keys.command]]
key = "prefix+shift+s"
type = "plugin_action"
command = "local.otty-snippets.open"
description = "snippets"
```

`⏎` 会把 snippet 输入到打开侧边栏时所在的窗格（来自 Herdr 的调用上下文，不会输入到侧边栏自己），`o` 只填入、不回车。`SNIPPETS_TARGET_PANE` 可以指定目标窗格。snippet 和分组与 Otty 视图用的是同一批文件，两边同步。

Herdr 没有在自己侧边栏内放 widget 的接口，所以插件打开的是一个分屏窗格——这是它提供的最接近的放置方式。详见 [plugins/herdr/README.md](plugins/herdr/README.md)。

## Rex 和 Tern

在 Rex 或 Tern 里，视图就是你干活的 shell 旁边的一个普通 pane。插件可以用快捷键或命令面板打开它：

```sh
snippets-view rex install     # Rex action "snippets"（命令面板里是 Snippets: Toggle View），alt+cmd+s
snippets-view tern install    # Tern 命令 "Snippets"，ctrl+alt+s
```

按下快捷键会在窗口右边缘打开一个侧边栏视图，宽度占窗口的 10%，并聚焦到视图。在 Rex 里侧边栏占满窗口的整个高度。Tern 只能拆分单个 pane，不能拆分整个布局，所以只要最右边那一列没有上下拆分，侧边栏就占满整个高度；否则它会放在那一列最上面的 pane 旁边。Tern 先按一半宽度打开 split，再缩到 10%（至少 12 列）。在别的 block 里再按，会跳到已打开的视图；在视图里按，会关掉它。视图打开时，以打开它的那个 block 作为目标。

- `rex install` 写入 `~/.config/rex/plugins/snippets/init.lua`（设置了 `$REX_CONFIG` 时放在它旁边），并在 `init.lua` 里加一段位于 `-- >>> snippets-view >>>` 标记行之间的代码来加载它，先用 `rex config check` 检查结果，再执行 `rex config reload`。`init.lua` 的其他内容不变。`--key K` 换快捷键（`--key ""` 不绑定），`--no-reload` 跳过 reload。`snippets-view rex uninstall` 会删掉这段代码和插件文件。
- `tern install` 用 `tern plugin install --force` 安装插件包，Tern 会随之重新加载插件。如果快捷键已被 Tern 的预设占用，Tern 会跳过插件的这个快捷键；可以在 Tern 的键盘设置里改（action 是 `plugin.snippets-view.toggle`）。`snippets-view tern uninstall` 会删除它。
- 两者都指向执行安装命令的这个二进制，挪动二进制后要重新执行一次。插件源码在 `plugins/` 下。

不装插件的话，自己分出一个 pane，在里面运行这个二进制：

```sh
rex split --split=right --ratio 10 -- ~/.local/bin/snippets-view
tern split @focused right -- ~/.local/bin/snippets-view
```

视图根据终端在 pane 里设置的环境变量（`TERM_PROGRAM`，以及 `REX_BLOCK` 或 `TERN_PANE`）判断自己运行在哪个终端里，而不是看装了哪些 CLI。发送走 `rex send` / `rex send-key` 或 `tern send`，两个终端都不需要额外打开什么设置。

点击视图会让它获得焦点，所以 snippet 会发到视图所在 tab 里的另一个终端 pane：当前聚焦的 pane（如果不是视图自己），否则是切换到视图之前你所在的 pane（一开始是插件打开它时所在的 block，即 `SNIPPETS_START_PANE`），否则是这个 tab 里唯一的另一个终端 pane。视图会订阅终端的事件流（`rex events`、`tern events`），每次焦点变化都记下当前聚焦的 pane，所以刚刚离开的 pane 也能记住；另外每秒再检查一次，防止漏掉事件。如果 tab 里有多个 pane，而视图启动后一个都没聚焦过，执行/填入会提示"没有可写入的终端 pane"；先点一下想要的 pane，再回到视图即可。`SNIPPETS_TARGET_PANE` 可以指定目标（Rex 的 block ID 或标签，Tern 的 block ID）。

## 文件

全部在 `~/.config/snippets-view/` 下：

- `recipes/*.ottyrecipe`：snippet 本身，用的是 Otty 的 recipe 格式，复制到 `~/.config/otty/recipes` 就能在 Otty 里用。写入是原子的。含未知字段的文件不会被改写。
- `groups.json`：分组、手动分配（`"none"` 表示固定在未分组）、颜色和界面状态。文件损坏时会被改名为 `groups.json.bad`。
- `trash/`：删掉的 recipe，文件名是 `<时间戳>-<id>.ottyrecipe`。
- `.version`、`snippets-view.bak`：install.sh 装上的 tag，以及上一个构建。

手动改动这些文件，一秒内这里就会更新。

## 开发

```sh
go vet ./... && go test ./...
go build -o /tmp/snippets-view .
```

打成通用版给同事（macOS，arm64 + x86_64）：

```sh
mkdir -p dist
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/arm64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/amd64 .
lipo -create dist/arm64 dist/amd64 -output dist/snippets-view
rm dist/arm64 dist/amd64
ditto -c -k --keepParent dist/snippets-view dist/snippets-view.zip
```

`-s -w` 去掉符号表和调试信息，体积从 21 MB 降到 16 MB，zip 约 5.4 MB。

体积主要来自语法高亮的 chroma：它的 `lexers` 包内嵌了全部 296 个语言定义（单独就占约 5 MB），只要 import 一次就会全部带上。要只带几个语言，得自己维护一份小的 `embed.FS` 和注册表，代价是没法自动识别语言，所以保持现状。

`main.go` 里的 `internal/noquery/` 必须保留。Bubble Tea 的 `init` 会查询终端背景色，最长等 5 秒，不回答的终端在这段时间面板是空白的。`noquery` 提前给出答案。module 改成标准路径 `github.com/…/snippets-view` 后，import 顺序不再能保证谁先跑；渲染器会保留先拿到的那个答案，所以它只是把赢面放到我们这边。

`main.go` 只负责启动，界面代码在 `internal/app/`。代码结构：`store.go`（recipe 和元数据文件）、`migrate.go`（把数据迁出 Otty 的目录）、`plugins.go`（`rex`/`tern install`；插件文件在 `plugins/`）、`meta.go`（分组规则、与 Otty 交互）、`host.go`（判断运行在哪个终端、选目标 pane）、`herdr.go` / `rex.go` / `tern.go`（其他终端）、`model.go`（状态、行、布局）、`update.go`（键盘、鼠标）、`actions.go`、`view.go` / `detail.go`（渲染）、`highlight.go`、`form.go`、`i18n.go`（全部界面文字）。`dist/` 放分发用的构建产物，不是源码。

## 分发

直接用[安装](#安装)里那一行命令：它会从 [latest release](https://github.com/elonnzhang/snippets-view/releases/latest) 拉通用版二进制（arm64 + x86_64），装了 Otty 的话还会自己写好配置，以后再跑同一行就是更新。snippet 数据不打包在里面：每个人从自己的 `~/.config/snippets-view/` 开始，如果有 Otty 的文本 snippet，会先一次性复制过来。在 Otty 里把 snippet 发送到 pane 需要 `ipc-allow-send-keys = true`，这个开关脚本留给他自己决定。

想手动安装的话，从 release 下载 zip（`snippets-view.zip`，改名前的 release 是 `otty-snippets-view.zip`），解压后把二进制放到 `~/.local/bin/snippets-view`，再加上这一行：

```toml
details-view = 'id="snippets" kind="tui" title="Snippets" icon="file" command="/Users/you/.local/bin/snippets-view" mobile="false"'
```

Agent 可以按 [SETUP-PROMPT.md](SETUP-PROMPT.md) 里的 prompt 自动完成安装。第一次运行如果被 Gatekeeper 拦下，右键 → 打开，或者执行 `xattr -d com.apple.quarantine ~/.local/bin/snippets-view`。
