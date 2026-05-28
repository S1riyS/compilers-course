# CompilerLabs

Учебный компилятор языка **mk1** (ITMO, курс компиляторов): лексер → парсер → AST → семантика → интерпретатор. Реализация на Go.

## Структура

```
cmd/mk1/          — CLI
internal/         — lexer, parser, ast, semantic, interpreter, optimizer, printer
examples/         — примеры .mk1
docs/PROJECT.md   — подробное описание проекта
```

## Быстрый старт

```bash
go test ./...
go run ./cmd/mk1 run --file examples/main.mk1
```

## CLI

```text
mk1 <tokens|ast|tree|check|run> [--code <исходник> | --file <путь>]
```

| Команда | Назначение |
|---------|------------|
| `tokens` | вывод токенов |
| `ast` | JSON AST (`--compare-opt` — до/после оптимизации) |
| `tree` | текстовое дерево |
| `check` | семантический анализ |
| `run` | проверка и выполнение |

Без `--code` и `--file` исходник читается из stdin.

### Массивы

```mk1
var a = [1, 2, 3];   // инициализация
print a[0];          // чтение по индексу
a[1] = 10;           // запись по индексу
```

Тип переменной: `array` (элементы одного примитивного типа: `number`, `string`, `boolean`).
