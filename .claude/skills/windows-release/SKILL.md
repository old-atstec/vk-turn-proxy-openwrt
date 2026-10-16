---
name: windows-release
description: Сборка, проверка и выпуск Windows-приложения VK TURN (zip для x64), установка или обновление на ПК, разработка Windows-части на Mac. Использовать, когда просят «собрать для Windows», «выпустить Windows-версию», «обновить на ПК», «проверить на Windows».
---

# Windows-приложение: сборка, выпуск, разработка

Устройство и решения — [windows/README.md](../../../windows/README.md); ручной прогон на ПК —
[docs/windows-testing.md](../../../docs/windows-testing.md). Решения владельца: **только x64**, UX
«запустил — нажал Включить» (как Clash Verge / Happ), TUN через **wintun** (альтернативы — системный
прокси, gVisor — обсуждались и отклонены), живая проверка — на отдельном ПК владельца (Windows-VM
на Mac нет).

## Версия

`windows/VERSION` — поднимать при каждом выпуске: `vkturn.exe` из нового архива сравнивает себя с
установленным по sha256 и, если отличается, переустанавливается через UAC (это и есть обновление).
Изменили `cmd/vk-turn-proxyd` — ещё и `PKG_RELEASE` пакета роутера (правило CLAUDE.md).

## Сборка

```sh
windows/build.sh     # windows/out/vkturn-<ver>-windows-amd64.zip + SHA256SUMS
```

- Exe — Go хоста (`CGO_ENABLED=0 GOOS=windows GOARCH=amd64 -trimpath -mod=readonly`), `vkturn.exe` с
  `-H windowsgui`.
- `wintun.dll` — единственный чужой бинарник: официальный `wintun-0.14.1.zip` с wintun.net, sha256
  zip закреплён в скрипте (`07c25618…ef51`, опубликован на wintun.net), dll amd64 —
  `e5da8447…dafce`. Кэш — `windows/.cache/` (в .gitignore). **Грабли:** из этой сети соединение с
  wintun.net замирает после ~16 КБ — скрипт качает 15-секундными соединениями с докачкой (`-C -`);
  никогда не запускать две загрузки в один файл (так однажды получился битый zip — его поймал хэш).
- Перед выпуском: `go test -count=1 ./cmd/... ./pkg/... ./tools/hygiene/` и
  `for p in ./cmd/vkturn ./cmd/vk-turn-proxyd ./pkg/proxy; do GOOS=windows go vet $p; done`
  (то же делает `tools/test.sh`).

## Разработка на Mac

- Логика — в платформонезависимых файлах `cmd/vkturn/*.go` с тестами на `fakePlatform`
  (`fakeplatform.go`); полный цикл туннеля в `tunnel_test.go` гоняет **сам тестовый бинарник как
  демон** (`VKTURN_FAKE_DAEMON`). Windows-only — `*_windows.go` (сервис, установка, окно, трей,
  iphlpapi/NRPT): на Mac они только компилируются, поэтому любая правка там — `GOOS=windows go vet`.
- Раскладки структур iphlpapi проверяются на этапе компиляции (`netcfg_windows.go`,
  `tray_windows.go`): неверный размер или смещение — сборка падает. Не убирать.
- Окно без Windows: `go build -o /tmp/vkd ./cmd/vk-turn-proxyd && go run ./cmd/vkturn -demo -daemon /tmp/vkd`
  → `http://127.0.0.1:47447/login?t=demo` (сеть фальшивая; демон без root не стартует — видна ошибка).
- Формат `.srs` — `pkg/srs` (комментарий пакета — спецификация по исходникам sing-box); фикстуры
  тесты пишут сами (`pkg/srs/srstest`), настоящие списки MetaCubeX в репозиторий не класть.

## Установка и проверка на ПК

1. Перенести zip на ПК, распаковать, запустить `vkturn.exe` → UAC один раз → окно.
2. Подключение: ссылка `vkturn://` из панели (`issue-connection` в репозитории vk-turn-proxy) или
   временный пир на VPS: «Новый ключ» в окне → `wg set wg-turn peer <pub> allowed-ips 10.66.66.<свободный>/32`
   (только рантайм; master-сессию `ssh -MNf vps` поднимает пользователь), после проверки удалить
   пира. Пир, добавленный при уже крутящихся сессиях, — переподключить туннель. Ключ роутера не брать.
3. Пройти [docs/windows-testing.md](../../../docs/windows-testing.md); что нашлось — записать туда же
   (раздел «Что нашлось на ПК», по образцу android/README.md) с датой, а исправления — коммитами.
4. Журнал — вкладка «Журнал» в окне; сервис — «Просмотр событий → Система». Диагностика DNS:
   `Get-DnsClientNrptPolicy`, `Resolve-DnsName <имя> -Server 127.0.0.1`, `route print -4`.

## Разработка на самом ПК (Windows)

- Go — официальный zip go.dev в `%LOCALAPPDATA%\vkturn-dev\go` (sha256 из `go.dev/dl/?mode=json`), в
  Git Bash: `export PATH="/c/Users/<user>/AppData/Local/vkturn-dev/go/bin:$PATH"`. Тесты и
  `windows/build.sh` идут здесь же (без `zip` — через `Compress-Archive`).
- Checkout — только с LF (`.gitattributes`); тесты демона на unix-биты прав на Windows пропускаются.
- Установку с UAC запускает **человек** (двойной щелчок по `vkturn.exe` из `windows\out\…`): из
  песочницы ассистента повышение прав падает с «The system cannot find the path specified». Если
  Claude запущен от администратора — `vkturn.exe install --user <SID>` и
  `"…\vkturn.exe" uninstall /quiet` идут напрямую, без UAC.
- **Песочница ассистента видит HKCU через свою копию**: её `Remove-ItemProperty`/`reg add` до настоящего
  реестра не доходят, а процессы из неё (и удаление, запущенное оттуда) пишут HKCU в ту же копию.
  Настоящее состояние — процессом вне песочницы: ярлык на `cmd /c reg query … > файл`, запущенный через
  `explorer.exe`. HKLM, службы, файлы, маршруты — настоящие.
- Окна повышенного процесса (вопросы установщика, UAC) автоматизация экрана нажать не может (UIPI).
- Окно сервиса — в браузерной панели по `http://127.0.0.1:47447/login?t=<ui-token>` (токен читается
  из `%ProgramData%\VK TURN\ui-token`); API — `/api/state`, `/api/log`, POST с заголовком
  `X-VKTurn: 1`. Куда ушли байты — `netsh interface ipv4 show subinterfaces`.

## Состояние (2026-10-16)

Первый прогон на ПК (0.1.6) пройден по разделам 1–3, 4 (без кабеля и сна), 5 и 6 (находки — в
docs/windows-testing.md): «по доменам» и «весь трафик» работают, сбой сервиса и удаление чистые,
приложение есть в «Параметры → Приложения». Не проверено: восстановление после сна (Wi-Fi этого
ноутбука после сна отваливается), Wi-Fi ↔ кабель, туннель до входа в Windows, снятие автозапуска трея
удалением на настоящем HKCU, Firefox/Chrome DoH, полные 5 минут «весь трафик». Значка у exe нет.
