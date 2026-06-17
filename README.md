# Whatsmeow Integration Expert Skill

Estrutura completa da skill de integração WhatsApp usando `go.mau.fi/whatsmeow`, com padrões de ACL, Event-Driven e Concorrência Segura.

A entrada principal é [SKILL.md](SKILL.md) — leia primeiro.

## Estrutura

```
whatsmeow-skill/
├── SKILL.md              ← PONTO DE ENTRADA (regras críticas + visão geral)
├── README.md             ← Este arquivo
├── preferences/
│   ├── types.md          ← Assinaturas completas da biblioteca
│   ├── protobufs.md      ← waE2E.Message (todos os tipos de mensagem)
│   └── config.yaml       ← Template YAML de configuração
└── scripts/
    ├── 01_connection_manager.go
    ├── 02_event_dispatcher.go
    ├── 03_media_sender.go
    ├── 04_group_manager.go
    ├── 05_download_media.go
    └── 06_mark_read_and_presence.go
```

## Pré-requisitos

- Go 1.21+
- `go.mau.fi/whatsmeow`
- SQLite ou PostgreSQL
- FFmpeg (transcodificação de mídia)

## Fluxo de uso recomendado

1. Leia [SKILL.md](SKILL.md) para regras críticas e padrões arquiteturais
2. Consulte [preferences/types.md](preferences/types.md) para assinaturas exatas
3. Consulte [preferences/protobufs.md](preferences/protobufs.md) para construir mensagens
4. Adapte os scripts em `scripts/` conforme necessário
