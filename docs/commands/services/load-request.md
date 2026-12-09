# Загрузка запроса: `App.Request` / `App.LoadRequest`

Код: [internal/command/common/request.go](../../../internal/command/common/request.go).

## Что делает

Собирает `model.Request` из того, что дала команда: конфига (`-c`, по
умолчанию `ai-skills.yaml`) или direct mode (`-t`/`-p`/`--subpath` — один
источник без конфига). Затем `LoadRequest` проверяет запрос валидатором
конфига — после него домен считает запрос валидным (невалидный запрос
глубже — panic, а не ошибка).

Шаги: `config.Parse` (только форма и типы, ошибки + warning об устаревших
ключах) → `config.Resolve` (только преобразования: пути абсолютные от
папки конфига, применение overrides командной строки) →
`config/validator.Validate` (все смысловые проверки).

## Вход

| Параметр | Тип | Назначение |
| --- | --- | --- |
| `src` | `common.Source` | `Config` (файл), или `Type`/`Path`/`Subpaths` direct mode |
| `override` | `config.Overrides` | переопределения из флагов команды (`--target`, `--dry-run`, `--add-relations`, ...) |
| `cwd` | `string` | рабочая папка; конфиг ищется от неё |

Читает файл конфига через `App.ReadFile`.

## Выход

- `Request`: `(model.Request, issues.ConfigIssues, error)` — запрос,
  предупреждения (устаревшие настройки), ошибка чтения/разбора.
- `LoadRequest`: `(model.Request, []issues.Reportable, bool)` — при
  ошибках печатает дерево проблем в stderr и возвращает `false`;
  предупреждения возвращаются команде, чтобы она напечатала их вместе со
  своими.

`base` (корень проекта) — папка конфига: от неё считаются target,
`temp_dir`, `.ai-skills/feedback/`, `.mcp.json`.

## Sequence

@import "../diagrams/load-request.mmd" {as="mermaid"}
