# PR Review Service

Сервис для автоматического назначения ревьюеров на PR с управлением командами и участниками

## Стек

- **Язык**: Go 1.24
- **База данных**: PostgreSQL 17
- **Фреймворк**: Gin
- **Миграции**: golang-migrate
- **API**: OpenAPI 3.0 (oapi-codegen)

## Архитектура

```
cmd/pr-review-service/     # точка входа приложения
internal/
  ├── handlers/            # http обработчики
  ├── service/            # бизнес-логика
  ├── repository/         # работа с бд
  ├── models/             # доменные модели
  ├── mappers/            # преобразование между слоями
  ├── config/             # конфигурация (получение .env с дефолтными значениями)
  └── migrate/             # функции миграций
migrations/                # sql миграции
```

## Запуск проекта

### docker Compose

```bash
make docker-up
# или
docker-compose up --build
```

Сервис будет доступен на `http://127.0.0.1:8080`

(Миграции применяются автоматически при запуске приложения)

## API

API спецификация находится в файле `openapi.yml`. После генерации кода (`make generate`) доступны следующие эндпоинты:

- `POST /pull-request/create` - создание pr с автоматическим назначением ревьюеров
- `POST /pull-request/merge` - слияние pr
- `POST /pull-request/reassign` - переназначение ревьюера
- `GET /user/{userId}/review` - получение списка pr для ревьюера
- `POST /team` - создание команды
- `GET /team/{teamName}` - получение информации о команде
- `POST /user/{userId}/active` - управление активностью пользователя
- `GET /users/statistics?user_id={userId}` - получение статистики назначений на ревью для пользователя (количество PR, где пользователь ревьюер)

## Makefile

- `make build` - сборка проекта
- `make run` - запуск проекта локально
- `make docker-up` - запуск через docker compose
- `make docker-down` - остановка docker compose
- `make docker-build` - пересборка и запуск docker compose
- `make generate` - Генерация api
- `make clean` - очистка артефактов сборки
- `make help` - справка по командам

## Особенности реализации

- Автоматическое применение миграций при запуске
- Идемпотентная операция merge PR
- Валидация на уровне сервиса (бизнес-логика отделена от репозитория)
- Настройка пула соединений с БД для оптимальной производительности
- Healthcheck для PostgreSQL в Docker Compose
- Эндпоинт статистики для пользователей (количество назначений на ревью)

## Линтер

Проект использует `golangci-lint` для проверки качества кода. Конфигурация находится в файле `.golangci.yml`.

Запуск линтера:
```bash
golangci-lint run
```

Линтер через Makefile:
```bash
make lint
```

## Нагрузочное тестирование

Для проверки соответствия SLI (5 RPS, 99.9% успешности, 99.9% запросов до 300ms) используется скрипт `stress-test.js` на базе k6.

Запуск нагрузочного тестирования:
```bash
k6 run stress-test.js
```

Тест проверяет:
- Поддержание нагрузки 5 RPS
- 99.9% успешных запросов
- 99.9% запросов отвечают до 300ms

Результаты запуска:
```
diszexuf@diszexuf-laptop:~/GolandProjects/avito-pr-reviews$ k6 run stress-test.js 

         /\      Grafana   /‾‾/  
    /\  /  \     |\  __   /  /   
   /  \/    \    | |/ /  /   ‾‾\ 
  /          \   |   (  |  (‾)  |
 / __________ \  |_|\_\  \_____/ 

     execution: local
        script: stress-test.js
        output: -

     scenarios: (100.00%) 1 scenario, 5 max VUs, 6m0s max duration (incl. graceful stop):
              * default: Up to 5 looping VUs for 5m30s over 2 stages (gracefulRampDown: 30s, gracefulStop: 30s)



  █ THRESHOLDS 

    http_req_duration
    ✓ 'p(99.9)<300' p(99.9)=134.85ms
    ✓ 'avg<100' avg=9.25ms
    ✓ 'p(95)<200' p(95)=28.59ms
    ✓ 'p(99)<250' p(99)=100.21ms

    http_req_failed
    ✓ 'rate<0.001' rate=0.00%


  █ TOTAL RESULTS 

    checks_total.......: 7504    22.690214/s
    checks_succeeded...: 100.00% 7504 out of 7504
    checks_failed......: 0.00%   0 out of 7504

    ✓ get team status is 200
    ✓ set active status is 200
    ✓ get PRs status is 200
    ✓ create PR status is 201 or 409

    HTTP
    http_req_duration..............: avg=9.25ms   min=470.94µs med=2.56ms  max=192.6ms p(90)=28.01ms  p(95)=28.59ms 
      { expected_response:true }...: avg=9.25ms   min=470.94µs med=2.56ms  max=192.6ms p(90)=28.01ms  p(95)=28.59ms 
    http_req_failed................: 0.00%  0 out of 7504
    http_reqs......................: 7504   22.690214/s

    EXECUTION
    iteration_duration.............: avg=840.23ms min=808.87ms med=836.7ms max=1.02s   p(90)=861.53ms p(95)=864.95ms
    iterations.....................: 1876   5.672554/s
    vus............................: 5      min=1         max=5
    vus_max........................: 5      min=5         max=5

    NETWORK
    data_received..................: 422 MB 1.3 MB/s
    data_sent......................: 1.2 MB 3.5 kB/s




running (5m30.7s), 0/5 VUs, 1876 complete and 0 interrupted iterations
default ✓ [======================================] 0/5 VUs  5m30s

```

## Вопросы и решения

В процессе разработки  проблем не возникло
