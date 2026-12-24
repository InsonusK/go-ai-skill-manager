# Пример: фильтрация скилов по тегам

Мини-источник из трёх скилов (`source/`), из которых конфиг
`ai-skills.yaml` выбирает только один — выражением в `tags`.

| Скил | Теги в frontmatter | `stack/go & !deprecated` |
|---|---|---|
| `go-cli` | `stack/go`, `app-type/cli` | выбран |
| `go-web` | `stack/go`, `app-type/web`, `deprecated` | отклонён (`deprecated`) |
| `python-tool` | `stack/python`, `app-type/cli` | отклонён (нет `stack/go`) |

Язык выражений (как в Python-CLI): `&`, `|`, `!`, скобки и
иерархические шаблоны `stack/*`, `stack/**`, `*`. Список выражений
объединяется по И. Отклонённый скил не загружается и не проверяется
вовсе; скил, догруженный по ссылке из выбранного (`add_relations`),
фильтр не проходит — он в выборке как связанный.

## Запуск

Из этой папки:

```console
$ aism validate -c ai-skills.yaml
Checked 1 skill(s): no problems

$ aism sync --dry-run -c ai-skills.yaml
Target default: …/examples/tags/.agents/skills
  create go-cli
Dry run: 1 skill(s), 1 target(s); nothing written
```

В выборку попал только `go-cli`; `go-web` и `python-tool` отклонены
выражением `stack/go & !deprecated` и потому не попадают в target.

## Что попробовать

Поменяйте выражение в `ai-skills.yaml` и повторите `sync --dry-run`:

- `"stack/python"` → только `python-tool`;
- `"app-type/cli"` → `go-cli` и `python-tool`;
- `"stack/go"` → `go-cli` и `go-web`;
- `"stack/go & app-type/web"` → только `go-web`;
- `"*"` → все три скилла с тегами;
- уберите `tags` совсем → все три.

Причина выбора записывается в маркер скилла (`.ai-skills-managed`) после
реального `sync`: поле `reason` с `subpath` и `tags` из конфига.
