# 命名与常量

## 命名

领域概念的名字以[架构说明](../../maintainers/architecture.md)为准，让读代码的人能对上文档中的概念；代码、注释和文档都采用相同叫法。

- 业务概念沿用架构说明中的叫法；职责或边界改变时同步相关章节。同一概念使用一致名称。
- 文件、标识符和测试名按行为或职责命名，不使用任务、工作包或决策编号。
- 名称结合包、receiver 和返回类型表达实际职责：`movie.Reader.Get` 已有充分上下文；`routing.Selector` 表达选线，`native.EntityService` 表达源专属实体能力集合。具体实现按行为命名，如 `movieClient`、`hostSelector`，避免 `Domain`、`Impl` 等泛化后缀及多余的设计模式标签。
- 叶包中的模型省略重复领域前缀，如 `media.Asset`、`imagesearch.Request`；不同操作的配置与结果保留区别，如 `imagesearch.LinkOptions`、`LinkResult`。分页读取、聚合全部页和无分页读取分别明确表达，例如 `ListMovies`、`AllMovies`、`ListRecent`。
- 字段与常量表达业务含义、身份和单位，如 `Dimension`、`TagIDs`、`ListID`、`DurationSeconds`、`SortPopularity`。避免用 `Info`、`Manager`、`Helper`、`Util` 等词掩盖职责。已有明确上下文的 JSON `Object`、页集合 `Items`、源对象 `Fields` 和信封 `Data` 保留其准确含义。
- 不用缩写，`Deps`、`Cfg`、`Mgr`、`Svc`、`Msg`、`Req`、`Resp`、`Tmp`、`Val` 都写完整单词。Go 惯例的短名不受此限：只在几行内使用的局部变量（如 `ctx`、`err`、`ok`、`i`、`n`、`msg`、`req`、`env`），以及一两个字母的方法接收者。字段、导出符号和作用域较大的变量仍写完整单词。`ID`、`URL`、`HTTP` 等首字母缩写词保持全大写。
- 包名用简短的小写名词，不用 `util`、`common`、`base`、`types` 这类包名。

## 接口实现声明

来源具体实现在结构体中内嵌所实现的公共接口，类型与方法放在对应领域文件；来源 Client 同样内嵌实际实现的原生接口。接口的全部方法继续由具体 receiver 显式实现，内嵌字段仅标明实现关系。新增接口方法时同步具体实现，并用本地类型检查核对显式方法覆盖。

例如，`movieClient` 内嵌 `movie.Service`，并显式声明 `Get`、`Search`、番号解析、磁力和评论方法。实现关系采用结构体内嵌声明，移除 `var _ Interface = Type{}` 断言；只声明真实领域契约，标准库中偶然满足的接口保持原样。

## 常量按语义归属

命名能解释隐含含义、表达稳定的业务概念或集中维护共享策略时，使用常量。先看使用处的职责，再决定是否复用同一写法。

CLI 声明命令用法、选项名、字符串默认值，或校验、分派用户输入时，直接写出用户能输入的原文。例如 `search --type` 的分支写 `case "actor":`，避免读者跳转到 `sdkentity.KindActor` 才能确认拼写。构造实体命令时用 `command.New(sdkentity.KindActor, "actor REF", …)`，前者指定查询和管道的实体类别，后者展示命令用法。

以下值由负责业务或执行策略的包定义：

- 供调用者选择的固定业务值，例如观看状态、实体类别、媒体类别，以及 JavDB 的分区、排序与排行周期。通用业务值归 SDK 对应叶包，JavDB 专属值归 `sdk/javdb`；保留现有 string 签名。
- 多处共享的同一默认策略，例如 HTTP 超时、评论条数和聚合分页上限。常量归执行策略的包；跨层调用优先由执行层应用默认值。各领域的默认值分别保留，搜索零值 limit 继续省略参数。
- 跨文件共享的同一协议标识，例如 App 版本和 startup 路径，归来源 wire 或对应 endpoint 所有者。

新增常量须有实际消费者。只有语义相同、需要同步变化的值才共享定义。避免为消除重复字面量引入包依赖、转发别名或转换函数。

JSON 字段键、UI 与错误文案、格式字符串、单次使用且清楚的路径、无业务含义的 0/1、标准库参数及测试期望值保留字面量。文件权限在实际共享的包内按需复用。
