# Загрузка и проверка скилов: `handler.FetchAndValidateSkills`

Код: [internal/domain/handler/fetch_and_validate_skills.go](../../../internal/domain/handler/fetch_and_validate_skills.go).

## Что делает

Наполняет `sourcing.SkillCatalog` скилами, которые выбирают источники
запроса, и проверяет их. Это первая половина `sync` и вся работа
`validate`. Сначала выбор по **всем** источникам (ссылки между источниками
и дубли имён видны только на полном каталоге), затем валидаторы
(`link-validator`, `skill-name-validator`) — даже если при выборе уже были
проблемы.

Выбор: `selector.SkillSelector` по каждому subpath (по умолчанию `.`)
вызывает `catalog.GetOrFetchByPath` — каталог лениво забирает репозиторий
через `sourcing.Manager` (кэш), находит и проверяет скилы
(`nested-skill`, `invalid-name`) и запоминает их. Каждому скилу
проставляется причина выбора (`Skill.SelectedBy`): фильтр, а скилу,
догруженному по ссылке при `add_relations`, — цепочка рефереров (её
строит `catalog.NoteRelation`, вызываемый из `Link.Skill`). Проблема
одного subpath не останавливает остальные; `source-acquire` и отмена
контекста прекращают источник.

## Вход

| Параметр | Тип | Назначение |
| --- | --- | --- |
| `sources` | `*sourcing.Manager` | провайдеры источников (acquire по `SourceKey`, кэш) |
| `req` | `model.Request` | прошёл `config/validator.Validate` |

## Выход

`(*sourcing.SkillCatalog, issues.SkillIssues)` — каталог (выбранные скилы
плюс, при `add_relations`, связанные) и все найденные проблемы; проблема
не останавливает остальную работу. Решение «стоп или нет» — только через
`issues.HasErrors`.

## Sequence

@import "../diagrams/fetch-and-validate.mmd" {as="mermaid"}
