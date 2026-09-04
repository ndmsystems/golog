# golog

Структурированный логгер поверх [zap](https://github.com/uber-go/zap). Пишет JSON
в stdout в формате приёмника логов: в корне — служебные `ts`, `level`, `caller`,
`msg`, разрешённые прикладные ключи (`err`, `source`, `host` и метаданные
приложения `app`, `version`, `build`, `platform`, `os`, `region`), а все
остальные поля записи — внутри вложенного объекта `ctx`.

## Правило

Сообщение записи — постоянный текст, значения переменных передаются отдельными
полями парами «ключ, значение».

```go
// нет
log.Error(ctx, "AddDevice error router already exists "+cid+" owner: "+email)

// да
log.Error(ctx, "AddDevice error router already exists",
	"router", cid, "owner", email, "network", networkUID)
```

```json
{"ts":"2026-07-13T02:29:10.123456789Z","level":"ERROR","caller":"devicesHandlers/add.go:41.AddDevice()",
 "msg":"AddDevice error router already exists",
 "ctx":{"router":"router.EA.0f950f10-1bbc-11ef-911a-cf144a499f4d",
        "owner":"dom2921608@yandex.ru",
        "network":"1e4f3d80-cb8a-41dc-9c78-b468f704d144"}}
```

Одинаковые события получают одинаковый `msg` — по нему их можно считать, искать и
группировать, а значения остаются машиночитаемыми полями.

## API

```go
log.Init(debug bool)

log.Debug(ctx, msg string, kv ...interface{})
log.Info(ctx, msg string, kv ...interface{})
log.Warning(ctx, msg string, kv ...interface{})
log.Error(ctx, msg string, kv ...interface{})
log.Panic(ctx, msg string, kv ...interface{}) // + panic()
log.Fatal(ctx, msg string, kv ...interface{}) // + os.Exit(1)
```

Первый аргумент — `context.Context`: из него берутся поля, общие для запроса
(см. «Поля из контекста»). Если контекста в этом месте нет, передают
`context.Background()`.

Когда из одного контекста пишется несколько записей, поля можно вычислить один
раз:

```go
lg := log.Ctx(ctx).With("cid", cid)
lg.Info("sync start")
lg.Error("sync failed", "err", err)
```

Значение без ключа не теряется: ошибка попадёт в корневое поле `err` (его
читает веб-интерфейс приёмника), остальные — в `arg1`, `arg2`, … внутри `ctx`.
Это страховка, а не способ вызова — ключ пишут явно.

## Поля из контекста

Экстракторы регистрируются один раз рядом с `Init` и добавляют поля во все
записи, где передан контекст:

```go
log.SetContextExtractors(log.ContextFields(
	log.ContextField{Key: ctxKeyUser, Field: "user"},
	log.ContextField{Key: ctxKeyNetwork, Field: "network", Index: true},
))
```

## Индекс

`log.UID(v)` помечает значение как идентификатор: оно пишется под своим ключом, а
копия попадает в поле `ids` — единственное, по которому строится индекс поиска.
`log.SetUIDAutoDetect(true)` включает то же самое для любых значений вида UUID.
