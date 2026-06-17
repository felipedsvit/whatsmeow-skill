---
name: whatsmeow-integration-expert
description: >
  Build robust, production-grade WhatsApp integrations in Go using
  go.mau.fi/whatsmeow. Covers the full lifecycle: connection & pairing,
  event-driven message handling (non-blocking), multi-tenant session
  management, media upload/download with transcoding, group management,
  newsletters/channels, presence, read receipts, and protobuf message
  construction. This skill is also the right one to use whenever the user
  mentions the whatsmeow Go library, WhatsApp Business API alternatives,
  multi-device protocol, waE2E protobuf messages, WhatsApp pairing codes,
  handling WhatsApp events like history sync (OOM risks), or building any
  kind of WhatsApp bot, gateway, or webhook integration in Go — whether
  for sending messages, receiving webhooks, managing groups at scale, or
  handling media like images, audio (OGG/Opus), documents, stickers (WebP),
  and polls. Trigger even when the user just says "WhatsApp bot" or "WA
  gateway" without naming the library.
---

# Whatsmeow Integration Expert

Skill especializada para construir integrações WhatsApp em Go com a biblioteca `go.mau.fi/whatsmeow`, aplicando padrões de engenharia como ACL, event-driven, e concorrência segura.

## Critical Implementation Rules

Estas 5 áreas são onde a maioria dos projetos falha em produção:

1. **Nunca bloqueie o Event Loop** — O `AddEventHandler` roda na goroutine do socket. Qualquer chamada lenta (banco, HTTP síncrono) dentro do handler acumula mensagens, causa timeout e desconexão. Use um channel bufferizado (capacity 1000+) com `select/default` para descartar se encher.

2. **Mutex hierarchy** — Gerencie o mapa de clientes multi-tenant com `sync.RWMutex`, mas nunca segure o lock durante operações de rede (`Connect()`, `PairPhone()`), ou você trava todas as outras instâncias.

3. **HistorySync = risco de OOM** — Quando um número recém-pareado conecta, o WhatsApp envia `events.HistorySync` com meses de mensagens (centenas de MB). Processe em lotes ou descarte se não for necessário para o negócio.

4. **Mídia requer transcodificação** — WhatsApp exige formatos específicos (OGG/Opus para áudio, WebP para stickers). Use FFmpeg antes de chamar `Upload()` — não tente forçar MP3 ou JPEG como sticker.

5. **Protobuf, não JSON** — Mensagens são construídas como structs `waE2E.Message`. Isole em DTOs antes de expor via HTTP; nunca retorne `waE2E.Message` para a camada HTTP.

## Reference Docs

- [preferences/types.md](preferences/types.md) — Assinaturas completas de todas as funções e tipos do whatsmeow (~628 linhas). Leia quando precisar de uma assinatura exata, parâmetros de função, ou tipos de retorno.
- [preferences/protobufs.md](preferences/protobufs.md) — Estrutura completa do `waE2E.Message` com exemplos de todos os tipos de mensagem (texto, imagem, vídeo, áudio, documento, sticker, reação, enquete, localização, contato).
- [preferences/config.yaml](preferences/config.yaml) — Template de configuração YAML para database, logging, media, reconnect e pairing.

## Scripts (código de referência)

Os scripts em `scripts/` são exemplos funcionais que podem ser adaptados:

| Script | Propósito |
|--------|-----------|
| `01_connection_manager.go` | Inicialização do store, criação do client, pareamento com código |
| `02_event_dispatcher.go` | Event loop não-bloqueante com channel bufferizado |
| `03_media_sender.go` | Download → Upload → envio de imagem |
| `04_group_manager.go` | CRUD de participantes em grupos |
| `05_download_media.go` | Download de mídia de mensagens recebidas |
| `06_mark_read_and_presence.go` | Marcar leitura, presença online/offline, indicador de digitação |

## Architecture Patterns

### Multi-tenant Session Management
- Um `map[string]*whatsmeow.Client` indexado por número de telefone
- `sync.RWMutex` para leitura concorrente, unlock antes de `Connect()`/`PairPhone()`
- Cada client tem seu próprio `EventDispatcher` com channel independente

### Event-Driven Pipeline
```
Socket → rawHandler (goroutine do whatsmeow) → channel bufferizado → processEvents (goroutine própria) → DTO → Webhook/RabbitMQ
```

### JID Handling
Sempre use `types.ParseJID()` para converter strings. Sufixos:
- `@s.whatsapp.net` — contatos
- `@g.us` — grupos
- `@newsletter` — canais
- `@broadcast` — transmissões

### Disconnect & Reconnect
Monitore `*events.Disconnected`. Se `IsLoggedOut` for true (logout forçado pelo celular), chame `client.Logout()` e gere novo pareamento. Habilite `EnableAutoReconnect` para quedas temporárias.

## Dependencies

- Go 1.21+
- `go.mau.fi/whatsmeow`
- `google.golang.org/protobuf`
- SQLite ou PostgreSQL (para `sqlstore`)
- FFmpeg (para transcodificação de mídia)
