# Синхронизация: `handler.SyncService.Run`

Код: [internal/domain/handler/sync.go](../../../internal/domain/handler/sync.go).

## Что делает

Синхронизирует скилы, которые выбирают источники запроса, во все target:

1. `FetchAndValidateSkills` — ошибки скилов останавливают работу здесь;
   предупреждения идут дальше в `SyncResult.Warnings`.
2. Базовый `TargetSkillCatalog` из загруженных скилов + конвейер `[flat]`
   — общая для всех target часть, делается один раз.
3. На каждый target — `Clone()` базового каталога и конвейер target
   (`claude-when-to-use` при адаптере `claude-property-adapter`, затем
   всегда `managed-marker`), снимок папки target (`State.Snapshot`) и
   `planning.Plan` (create/update/remove, чужие папки — `unmanaged-target`).
4. Только если все target спланировались без проблем и это не dry run —
   запись (`Writer.Apply`) по порядку target.

Проблема где угодно — ни один target не тронут; сбой диска при записи
может остановиться после части target.

## Вход

| Параметр | Тип | Назначение |
| --- | --- | --- |
| `req` | `model.Request` | прошёл `config/validator.Validate`; источники, target, `RemoveOrphans`, `DryRun` |

Поля сервиса: `Sources *sourcing.Manager`, `State interfaces.StateReader`,
`Writer interfaces.PlanWriter` (на практике — один `filesystem.Store`).

## Выход

`(SyncResult, error)`:

- `SyncResult.Skills` — имена синхронизированных скилов в порядке
  загрузки;
- `SyncResult.Plans` — план на target, в порядке `req.Targets` (для dry
  run — только они);
- `SyncResult.Warnings` — предупреждения выбора и трансформеров, каждое
  один раз;
- `error` — `issues.SkillIssues` (проблемы скилов), `issues.TargetIssues`
  (проблемы target) или сбой инфраструктуры.

## Sequence

@import "../diagrams/sync-service.mmd" {as="mermaid"}
