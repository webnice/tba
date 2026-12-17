## Project tooling makefile
##
## Проектные переопределения команд Makefile.
## Команды, не используемые проектом, оставлены пустыми.

## Сценарий по умолчанию - отображение доступных команд.
## Цель объявлена первой в файле, иначе сценарий по умолчанию перехватывается
## первой же целью-пустышкой (embed, build и последующими).
default: help
.PHONY: default

## Встраивание статических ресурсов в приложение.
embed:
.PHONY: embed

## Компиляция проекта.
build:
.PHONY: build

## Запуск приложения в режиме разработки.
dev:
.PHONY: dev

## Запуск приложения в продакшн режиме.
run:
.PHONY: run

## Принудительное завершение процесса запущенного приложения.
kill:
.PHONY: kill

## Вывод на экран версии приложения.
version: v
.PHONY: version
v:
.PHONY: v

## Сборка RPM пакета.
rpm:
.PHONY: rpm

## Создание директорий миграций.
migration-mkdir:
.PHONY: migration-mkdir

## Команды инструментов миграций.
migration-commands:
.PHONY: migration-commands

## Проверка форматирования исходного кода; завершается ошибкой при наличии неформатированных файлов.
fmt-check:
	@files=$$(gofmt -l $$(find . -type d -name vendor -prune -o -type f -name '*.go' -print)); if [ -n "$$files" ]; then echo "Неформатированные файлы:"; echo "$$files"; exit 1; fi
.PHONY: fmt-check

## Проверка кода анализатором go vet.
vet:
	@go vet ./...
.PHONY: vet

## Статический анализ кода.
lint:
	@go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
.PHONY: lint

## Помощь по дополнительным командам проекта.
define PROJECT_HELP
	@echo "    fmt-check            - Проверка форматирования исходного кода."
	@echo "    vet                  - Проверка кода анализатором go vet."
	@echo "    lint                 - Статический анализ кода."
endef
export PROJECT_HELP
