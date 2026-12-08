# Обратная связь: `handler.FeedbackService`

Код: [internal/domain/handler/feedback.go](../../../internal/domain/handler/feedback.go).

## Что делает

Доменный сервис команды `feedback` и MCP-инструментов: черновик отзыва,
его просмотр, отправка и отказ. Источник скила сервис не принимает — берёт
его из маркера `.ai-skills-managed` папки скила в первом target, где тот
есть. `local`-источник и тип источника без трекера — ошибка до записи
черновика.

Отправляет только пользователь: `Send` требует хеш показанного текста —
правка файла черновика после подтверждения отменяет его. Сбой трекера
оставляет черновик в статусе `draft`.

Методы:

| Метод | Что делает |
| --- | --- |
| `Draft(ctx, targets, input)` | пишет черновик `.ai-skills/feedback/<дата>-<скил>-<slug>.md`, возвращает preview |
| `Preview(ctx, id)` | читает черновик, собирает issue и хеш |
| `Pending(ctx)` | все черновики в статусе `draft`, по порядку id (для `send all`) |
| `Send(ctx, id, hash)` | проверяет статус и хеш, открывает issue, помечает черновик `sent` |
| `Decline(ctx, id)` | помечает черновик `declined`; файл остаётся |

## Вход

Поля сервиса: `Markers interfaces.MarkerReader`,
`Drafts interfaces.FeedbackDrafts` (папка от корня проекта),
`Trackers map[string]interfaces.IssueTracker` (по типу источника), `Now`,
`Version`. Для `Draft` — `FeedbackInput{Skill, Kind, Title, Body}`;
`Kind` — `bug` (метка `bug`) или `improvement` (метка `enhancement`).

## Выход

- `Draft`/`Preview`: `FeedbackPreview{Draft, Issue, Hash}` — черновик,
  итоговый issue (тело + блок контекста: скил, путь в источнике, коммит,
  версия CLI) и хеш показанного текста.
- `Send`: черновик со статусом `sent` и ссылкой на issue; ошибка, если
  статус не `draft`, текст пуст или хеш не сошёлся.

## Sequence

@import "../diagrams/feedback-service.mmd" {as="mermaid"}
