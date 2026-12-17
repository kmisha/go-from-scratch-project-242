# Анализатор размера диска (Go)

[![hexlet-check](https://github.com/kmisha/go-from-scratch-project-242/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/kmisha/go-from-scratch-project-242/actions)

Консольная утилита, которая считает размер файла или директории с флагами рекурсивного обхода, человекочитаемого формата и учёта скрытых файлов.

Учебный проект Хекслета: https://ru.hexlet.io/programs/go-from-scratch


## Стек

- Go 1.26+
- urfave/cli v3

## Установка

Для сборки нужны Go и Make.

```bash
git clone https://github.com/kmisha/go-from-scratch-project-242.git
cd go-from-scratch-project-242
make build
```

## Использование

[Демонстрация на asciinema](https://asciinema.org/a/Q7Q6goclzFTL6Qpt) · [Запись в репозитории](docs/demo.cast)

Для локального просмотра выполните `asciinema play docs/demo.cast`.

По умолчанию учитываются только обычные файлы первого уровня. Утилита пропускает символические ссылки. Размер и путь разделены табуляцией.

```bash
./bin/hexlet-path-size testdata/test.txt
./bin/hexlet-path-size -a testdata
./bin/hexlet-path-size -r -H -a testdata
```

- `-r`, `--recursive` учитывает вложенные каталоги.
- `-a`, `--all` включает скрытые файлы и каталоги.
- `-H`, `--human` выбирает единицу от B до EB с шагом 1024.

## Проверка

`make test` запускает тесты. Для `make lint` и `make lint-fix` нужен golangci-lint v2.

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
