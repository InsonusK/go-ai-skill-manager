# Команда `mcp`

Код: [internal/command/mcp.go](../../internal/command/mcp.go) (serve),
[internal/command/mcp_install.go](../../internal/command/mcp_install.go)
(install/uninstall), сервер — [internal/mcpserver](../../internal/mcpserver).

## Что делает

- Без действия — MCP-сервер на stdio с инструментами `feedback_draft` и
  `feedback_submit`: агент создаёт черновик, подтверждение — диалогом
  клиента (elicitation, multi round-trip с хешем показанного текста),
  отправляет только пользователь. Конфиг перечитывается на каждый вызов;
  корень проекта — `CLAUDE_PROJECT_DIR`, если задан. stdout занят
  протоколом.
- `install` — записывает этот сервер в `.mcp.json` рядом с конфигом
  (для Claude Code), сохраняя прочее содержимое.
- `uninstall` — удаляет запись.

## Вход

Общий флаг: `-c`, `--config FILE`. Флаги действий:

| Флаг | Действие | Назначение |
| --- | --- | --- |
| `--name NAME` | install, uninstall | ключ сервера в `mcpServers` (по умолчанию `ai-skill-manager`) |
| `--replace` | install | перезаписать другую запись под этим именем |

Плюс [глобальные флаги](README.md#глобальные-флаги-любой-команды).

`install` пишет в `command` имя, под которым запущен инструмент, если оно
находит этот же файл в PATH (файл коммитится — на другой машине другой
абсолютный путь), иначе абсолютный путь с предупреждением; `-c` с именем
не `ai-skills.yaml` попадает в `args` сервера.

Читает: конфиг, `.mcp.json`; serve читает `CLAUDE_PROJECT_DIR`. Пишет:
`.mcp.json` (install/uninstall).

## Выход

- serve: stdout — только протокол MCP; ошибки — в stderr; код 0, пока
  клиент не отключился, 1 при сбое сервера.
- install: stdout — `Added MCP server <name> to .mcp.json: ...` (или
  `already in`, код 0); другая запись без `--replace` — отказ, код 1;
  невалидный JSON — ошибка, файл не трогается.
- uninstall: `Removed MCP server ...` или `nothing to remove`, код 0.
- 2 — ошибка разбора аргументов.

## Sequence

Сервер (вызовы инструментов):

@import "./diagrams/mcp-serve.mmd" {as="mermaid"}

Установка (uninstall — то же чтение, удаление ключа и запись):

@import "./diagrams/mcp-install.mmd" {as="mermaid"}
