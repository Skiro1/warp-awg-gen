# TODO (audit)

Проверки выполнены: `go vet ./...`, `go test ./...` (нет тестов), `go build`, `gofmt -l .`, `go mod tidy -diff`, `warp-awg-gen.exe -h`. Реальный запуск генерации (регистрация WARP/API) не выполнялся.

## Критично / функциональные баги
- [x] Исправить `--transport none` (CLI: `--transport none` теперь маппится в `mask=none` при отсутствии явного `--mask`): сейчас не отключает CPS. В `main.go` условие `flags.Transport != "" && flags.Transport != "none" && cfg.Mask == "random"` не маппит `none` в `mask=none`, поэтому при дефолте `mask=random` CPS всё равно генерируется. Это противоречит README/README.ru.
- [~] Частично: `transport` трактуется как legacy alias для `mask` (CLI alias работает; YAML alias применяется только для quic/dns/sip когда mask=random). `Default().Transport` теперь пустой. Полная унификация/валидация ещё нужна.
- [ ] Реализовать реальный "plain WG" режим (или явно убрать/переименовать). Сейчас даже при отключённом CPS конфиг всегда содержит AWG/Amnezia-поля:
  - `ConfigToAWGParams()` всегда возвращает defaults (S1-S4/H1-H4/Jc/Jmin/Jmax).
  - `template.Build()` всегда пишет AWG-параметры (при non-nil) и всегда дописывает `ContentPaddingAddition`, `RekeyAfterTime`, `RekeyTimeout`, `RejectAfterTime`, `KeepaliveTimeout`, `MaxHandshakeAttempts`, `RandomTrailers`, `DisableCookies`.
- [x] Реализовать заявленное влияние `mask` на структуру I2-I5 (quic/dns/sip/random) или поправить документацию. `GenerateCPS()` теперь использует маско-зависимые профили размеров/числа блоков I2-I5 (quic/dns/sip/random; unknown -> random-like). I1 по-прежнему реальный WARP QUIC payload.
- [x] Исправить несоответствие дефолтов endpoint в коде/help/README/example: help/README/example приведены к фактическому поведению (auto-select fastest by TCP latency test).

## Корректность / поведение
- [x] Поддержать `reg_cache` и `fresh_reg` из YAML (или удалить поля из конфига). `Merge` копирует поля; `main.go` использует YAML значения как fallback при дефолтных CLI значениях.
- [~] Частично: YAML `transport` (quic/dns/sip) маппится в mask при дефолтном random; `none` из YAML намеренно не форсится (во избежание поломки старых конфигов) — нужна явная политика/валидация.
- [x] Убрать/задокументировать скрытый побочный эффект `--from-hex`: при валидном hex и `mask=random` код по-прежнему отключает I2-I5, но теперь пишет явный log; сообщение об ошибке уточнено (even length).
- [~] Добавить валидацию конфига/флагов: диапазоны Jc/Jmin/Jmax/S1-S4, формат H1-H4, допустимые значения mask/transport, mtu/keepalive, формат endpoint. (Сделано базово: config.Validate() проверяет mask/transport/mtu/keepalive и jmin<=jmax; вызывается из loadConfig(). Остальное pending.)
- [x] Разрешить явную установку `0` через CLI там, где это осмысленно (или задокументировать ограничение). Для `jc/jmin/jmax/keepalive/mtu` используется sentinel `-1` (как для S1-S4); `0` теперь можно передать явно.
- [x] Проверять результат регистрации: учитывать `wrapped.Success` в `Register()` (с защитой на пустой result), не игнорировать ошибку включения `warp_enabled` (теперь warning).
- [x] В `ApplyLicenseKey()` использовать префикс, на котором прошла регистрация (сейчас хардкод `apiPrefixes[0]`). Реализован fallback-перебор всех префиксов.
- [x] При пустых/невалидных peers/адресах в ответе API возвращать понятную ошибку вместо генерации битого `[Peer]` (пустой `PublicKey`/`Endpoint`).
- [ ] Уточнить поведение с license+cache: при неуспешном применении license не сохранять «успешный» кэш как финальный без пометки; при использовании кэша явно сообщать, что license не пере-применяется (сейчас так и есть, но UX спорный).
- [x] Валидировать данные при загрузке кэша (`nil`/пустые ключи, registration/config/addresses/peers).

## Сеть / endpoint selection
- [ ] Убрать/ограничить скрытый сетевой I/O из `Build()`: выбор endpoint через DNS+TCP probing выполняется внутри сборки конфига. Рассмотреть явный шаг/флаг.
- [ ] Пересмотреть критерий "fastest endpoint": сейчас измеряется TCP connect к порту 443, затем выбирается случайный WARP-порт из списка (порт не проверяется).
- [ ] Рассмотреть использование endpoint из ответа WARP API (peer endpoint) как опцию/дефолт.

## Безопасность / надёжность
- [x] Ужесточить права на файл кэша регистрации (содержит private key + token): сейчас `0644` (`internal/warp/register.go`). Теперь `0600` (существующие файлы не переписываются автоматически).
- [x] Убрать небезопасные fallback’ы при ошибках crypto/rand (`randomHex` -> `"0000"`, `randomCPSHex` -> `""` -> потенциально некорректный CPS). Теперь при ошибке crypto/rand сохраняется корректная длина/формат (zeroed bytes) вместо сломанного/короткого значения.
- [x] В `HexToCPS` отклонять нечётную длину hex (после очистки), а не только `< 64` символов. Добавлен тест.
- [ ] Добавить проверки ошибок/границ в парсинге/генерации (в т.ч. обработка неожиданных API-ответов).

## Качество кода / техдолг
- [x] Удалить мёртвый код: пустой `if !strings.HasSuffix(conf, "\n") { }` в `main.go` (удалён; удалён неиспользуемый импорт `strings`).
- [x] Прогнать `gofmt` на: `internal/awg/endpoint.go`, `internal/awg/template.go`, `internal/config/config.go`, `internal/warp/register.go`.
- [x] Добавить тесты (минимум): `config.Merge/ConfigToCPS/ConfigToAWGParams`, `pcap.HexToCPS`, `awg.GenerateCPS` (маски/none), `awg.Build` (валидный конфиг, отсутствие peers/endpoint), `warp` cache load/save/expired. Добавлено много тестов разных типов (table-driven, edge cases, validation/errors, round-trip): `internal/config/*_test.go`, `internal/awg/*_test.go`, `internal/pcap/*_test.go`, `internal/warp/*_test.go`. Текущее количество `go test ./... -v` RUN: 85.
- [x] Убрать лишние `fmt.Sprintf` для констант и хвостовые пробелы в строках шаблона (`template.go`).
- [x] Упростить `warpAllowedIPs` (убрать `"" + ...`).
- [ ] Убрать дублирование HTTP-логики в `warp/register.go` (`Register` вручную строит запрос вместо общего helper).
- [x] Привести go.sum к нормализованному виду (после go mod tidy остаётся только line-ending diff). Проверено: go mod tidy не внёс содержательных изменений; diff был только line-ending/шум.
- [~] Частично синхронизировано (transport/mask, endpoint default, `--mask none` примеры, README.ru основные места). Нужна ещё полная вычитка README/README.ru.

