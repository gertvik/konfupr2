# Konfupr2 - Анализатор пакетов

Минимальное CLI-приложение для анализа пакетов с конфигурацией в формате TOML.

## Требования

- Go 1.21 или выше

## Установка

```bash
go mod download
go build -o konfupr2 .
```

## Использование

```bash
./konfupr2 -config config.toml
```

Или с указанием другого пути к конфигурационному файлу:

```bash
./konfupr2 -config /path/to/config.toml
```

## Конфигурация

Приложение использует конфигурационный файл в формате TOML. Пример файла `config.toml`:

```toml
package_name = "example-package"
repository_url = "https://github.com/example/repo"
test_repository_mode = "remote"
package_version = "1.0.0"
ascii_tree_output = true
filter_substring = "example"
```

### Параметры конфигурации

- `package_name` (обязательный) - Имя анализируемого пакета
- `repository_url` (обязательный) - URL-адрес репозитория или путь к файлу тестового репозитория
- `test_repository_mode` (обязательный) - Режим работы с тестовым репозиторием: `local`, `remote`, или `file`
- `package_version` (обязательный) - Версия пакета
- `ascii_tree_output` (обязательный) - Режим вывода зависимостей в формате ASCII-дерева (true/false)
- `filter_substring` (опциональный) - Подстрока для фильтрации пакетов

## Обработка ошибок

Приложение проверяет все обязательные параметры и выводит подробные сообщения об ошибках, если:

- Файл конфигурации не найден или не может быть прочитан
- Формат TOML некорректен
- Обязательные параметры отсутствуют или имеют недопустимые значения
- Режим работы с репозиторием указан неверно

## Пример вывода

```
=== Параметры конфигурации ===
package_name: example-package
repository_url: https://github.com/example/repo
test_repository_mode: remote
package_version: 1.0.0
ascii_tree_output: true
filter_substring: example
==============================
```

