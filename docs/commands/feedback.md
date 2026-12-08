# Команда `feedback`

Код: [internal/command/feedback.go](../../internal/command/feedback.go).
Пользовательское описание: [../feedback.md](../feedback.md).

## Что делает

Отзыв (баг или предложение) в источник скила — GitHub issue. Три этапа:
черновик (файл `.ai-skills/feedback/<id>.md` рядом с конфигом,
коммитится с проектом), подтверждение пользователем, отправка. Агент может
создать черновик, но отправляет только человек: `send` спрашивает `[y/N]`
и работает лишь в терминале.

Действия: `draft`, `show`, `send ID|all`, `decline ID`. `ID` — имя
черновика, его файл или путь.

## Вход

Общий флаг: `-c`, `--config FILE` — конфиг (по умолчанию `ai-skills.yaml`);
его папка — корень проекта (от неё ищутся target и `.ai-skills/feedback/`).

Флаги `draft`:

| Флаг | Назначение |
| --- | --- |
| `--skill NAME` | скил, как папка в target; источник берётся из его маркера `.ai-skills-managed` |
| `--kind KIND` | `bug` или `improvement` (метки `bug`/`enhancement`) |
| `--title TEXT` | заголовок issue, одна строка |
| `--body TEXT` / `--body-file FILE\|-` | текст issue; `-` — stdin |

Остальные действия принимают только ID. Плюс
[глобальные флаги](README.md#глобальные-флаги-любой-команды).

Читает: конфиг, маркеры скилов в target, файлы черновиков; для `send` —
ответ пользователя из stdin (только терминал). Пишет: файлы черновиков;
`send` открывает issue через API GitHub (токен — `GH_TOKEN`/`GITHUB_TOKEN`/
`gh auth token`).

## Выход

- stdout: `draft` — путь к файлу черновика и текст issue; `show` — статус
  и текст; `send` — показ issue, вопрос, `Sent: <url>` или `Not sent.`;
  `decline` — подтверждение.
- stderr: ошибки (нет скилов с маркером, local-источник, сбой трекера).
- Код выхода: 0 — успех (в т.ч. «Not sent.»); 1 — ошибка или нет
  терминала для `send`; при `send all` сбой одного черновика не
  останавливает остальные, код 1; 2 — ошибка разбора аргументов.

## Sequence

Черновик:

@import "./diagrams/feedback-draft.mmd" {as="mermaid"}

Отправка (`send ID` и `send all` — каждый черновик подтверждается отдельно):

@import "./diagrams/feedback-send.mmd" {as="mermaid"}
