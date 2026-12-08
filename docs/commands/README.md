# Команды CLI (`internal/command`)

Документация для разработчика: как устроена командная оболочка `aism` —
разбор аргументов, входы и выходы каждой команды и потоки вызовов между
`internal/command`, `internal/command/common` и доменными обработчиками.
Пользовательский справочник флагов и конфигурации — в
[../api/reference.md](../api/reference.md).

## Устройство

- `cmd/ai-skill-manager/main.go` — единственная точка сборки: разбирает
  аргументы (`command.Parse`), настраивает логи/профиль по глобальным
  флагам, собирает `common.App` (порты: провайдеры источников, ФС, трекеры
  задач, stdio) и вызывает `command.Execute`.
- `command/command.go` — глобальные флаги (до и после имени команды),
  поиск команды, общий help, `Execute`. Ошибка разбора аргументов — код 2.
- Каждая команда — свой файл и тип с методами `Name/Summary/Parse/Help/Run`
  (интерфейс `common.Command`): [sync](sync.md), [validate](validate.md),
  [feedback](feedback.md), [mcp](mcp.md).
- `command/common` — общее: таблица флагов `Flag` (по ней и разбор, и
  help), порты `App`, загрузка запроса (`Request`/`LoadRequest`), печать
  проблем (`PrintIssues`).

## Коды выхода

| Код | Когда |
| --- | --- |
| 0 | успех (предупреждения W... не мешают) |
| 1 | ошибки конфига, скилов или target (E...), сбой операции |
| 2 | ошибка разбора аргументов (неизвестный флаг, лишний аргумент) |

Проблемы печатаются деревом в stderr (`PrintIssues`); итог работы — в
stdout. У `mcp` без действия stdout занят протоколом MCP.

## Глобальные флаги (любой команды)

`--debug`, `--color auto|always|never`, `--profile`,
`--profile-output FILE`, `--mem-profile-output FILE`, `--version`,
`-h`/`--help` (с ним ошибки разбора команды не важны — печатается её
help).

## Команды

| Команда | Что делает | Страница |
| --- | --- | --- |
| `sync` | загружает скилы источников, проверяет, пишет в target | [sync.md](sync.md) |
| `validate` | те же проверки без записи | [validate.md](validate.md) |
| `feedback` | черновик отзыва в источник скила; отправляет только пользователь | [feedback.md](feedback.md) |
| `mcp` | MCP-сервер (stdio) с инструментами feedback; install/uninstall в `.mcp.json` | [mcp.md](mcp.md) |

## Переиспользуемые блоки (services)

Общие потоки, которые команды вызывают, вынесены в отдельные страницы:

- [services/load-request.md](services/load-request.md) — `App.Request` /
  `LoadRequest`: конфиг → `config.Parse` → `config.Resolve` →
  `config/validator.Validate`.
- [services/fetch-and-validate.md](services/fetch-and-validate.md) —
  `handler.FetchAndValidateSkills`: наполнение каталога скилами и их
  проверка (выбор по subpath, догрузка по ссылкам при `add_relations`).
- [services/sync-service.md](services/sync-service.md) —
  `handler.SyncService.Run`: трансформация под каждый target, планирование
  и запись.
- [services/feedback-service.md](services/feedback-service.md) —
  `handler.FeedbackService`: черновик, просмотр, отправка, отказ.

Диаграммы лежат в [diagrams/](diagrams/) и вставляются в страницы директивой
`@import "./diagrams/sync.mmd" {as="mermaid"}`: для предпросмотра в
VS Code нужно расширение Markdown Preview Enhanced (`Markdown Preview
Enhanced: Open Preview to the Side`), встроенный предпросмотр их не
показывает.
