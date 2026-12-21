# smart-path · панель команды

Минималистичная внутренняя панель для показа и отладки оркестратора. React + TypeScript (Vite), без UI-библиотек.
Работает только с текущим API бэкенда, бэкенд не меняется.

## Страницы

| Страница | Что на ней |
|---|---|
| **Обзор** | Три оси метрик: конверсия, стоимость, скорость/надёжность; smart против cheap на живом потоке; кнопка «Поток платежей»; состояние каналов |
| **Платежи** | Последние 200 платежей с фильтрами; сценарий «повторный запрос» (идемпотентность); по клику — путь платежа: попытки, причины выбора, снимок кандидатов со score |
| **Каналы** | Параметры и состояние автоотключения; правка; сценарии «Уронить / Замедлить / Выключить / Восстановить» |
| **Сравнение** | `POST /routing/compare`: cheap и smart на одинаковом потоке событий с фиксированным сидом |

### Как считаются метрики

По `GET /payments?limit=200` и `GET /payment/{id}/attempts` каждого платежа (попытки завершённых платежей кешируются во вкладке).

- **Конверсия** — `success / (success + failure)`. `indeterminate` — промежуточный статус (идёт сверка), он считается «в работе».
- **Стоимость** — комиссия канала, через который прошёл успешный платёж (берётся из снимка кандидатов попытки).
- **Скорость** — сумма задержек всех попыток платежа: среднее и p95. **Надёжность** — сколько каналов понадобилось на платёж и доля платежей с переключением.

### Ограничения текущего API (бэкенд не трогаем)

- В ответе `/payments` нет времени создания: время платежа берётся из его первой попытки.
- Нет журнала автоотключений: видно только текущее состояние канала и `disabledUntil`.
- `successPercent` и `latencyMs` канала — одновременно настройка симулятора и скользящая статистика. Исходные значения
  панель запоминает в `localStorage`, чтобы их можно было восстановить. Из-за этого же «уроненный» канал быстро
  «выздоравливает»: ответы «нет средств» и подтверждённые сверкой таймауты засчитываются ему как успех.

## Локальная разработка

```bash
# бэкенд, как обычно
docker compose up -d --build

cd front
npm install
npm run dev            # http://localhost:5173, /api проксируется на localhost:8080
# другой адрес API:  API_TARGET=http://host:8080 npm run dev
```

## Деплой в Яндекс Облако

Схема: одна ВМ в Compute Cloud, на ней `docker compose` со всем стеком. Наружу открыт только 80-й порт nginx панели.
nginx отдаёт статику, проксирует `/api/*` на Go-сервис (CORS не нужен) и закрывает всё общим паролем (HTTP Basic Auth).

```
браузер ──80──▶ web (nginx: пароль, статика, /api → smart-path:8080) ──▶ smart-path ──▶ postgres, kafka
```

### 1. ВМ

- Compute Cloud → создать ВМ: Ubuntu 24.04 LTS, **2 vCPU, 4 ГБ RAM** (Kafka и Postgres на 2 ГБ тесно), диск 20 ГБ, публичный IP.
- Группа безопасности: входящие TCP 22 (лучше только с ваших IP) и TCP 80. Порты 8080, 5432, 9092 открывать не нужно:
  `compose.deploy.yaml` их и так не публикует.

Через CLI `yc` то же самое примерно так:

```bash
yc compute instance create \
  --name smart-path \
  --zone ru-central1-a \
  --cores 2 --memory 4GB \
  --create-boot-disk image-folder-id=standard-images,image-family=ubuntu-2404-lts,size=20GB \
  --network-interface subnet-name=default-ru-central1-a,nat-ip-version=ipv4 \
  --ssh-key ~/.ssh/id_ed25519.pub
```

### 2. Docker на ВМ

```bash
ssh yc-user@<IP>
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER && exit   # перелогиниться
```

### 3. Запуск

```bash
git clone https://github.com/commando-team/smart-path.git && cd smart-path
cp .env.example .env
nano .env        # смените DB_PASSWORD и PANEL_PASSWORD
docker compose -f compose.yaml -f compose.deploy.yaml up -d --build
```

Панель: `http://<IP>/`, логин `team` (или `PANEL_USER`), пароль из `PANEL_PASSWORD`. Без `PANEL_PASSWORD` контейнер
панели не стартует. Проверка без пароля: `curl http://<IP>/healthz`.

Обновление после `git pull`: та же команда `up -d --build`.

### 4. HTTPS (следующий шаг)

Basic Auth по чистому HTTP передаёт пароль почти открытым текстом. Для показа внутри команды это терпимо, но лучше
добавить TLS: домен + Let's Encrypt-сертификат, например через Yandex Certificate Manager и L7-балансировщик перед ВМ
или certbot прямо на ВМ.
