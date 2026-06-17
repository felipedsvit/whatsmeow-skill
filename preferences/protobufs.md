# Protobuf Reference — waE2E.Message

Todas as mensagens enviadas pelo whatsmeow usam structs Protobuf do pacote `go.mau.fi/whatsmeow/proto/waE2E`.

## waE2E.Message (Top-Level)

```go
type Message struct {
    Conversation            *string               // Mensagem de texto simples
    ExtendedTextMessage     *ExtendedTextMessage   // Texto com URL preview
    ImageMessage            *ImageMessage          // Imagem
    VideoMessage            *VideoMessage          // Vídeo
    AudioMessage            *AudioMessage          // Áudio
    DocumentMessage         *DocumentMessage       // Documento (PDF, etc)
    StickerMessage          *StickerMessage        // Sticker
    ContactMessage          *ContactMessage        // Contato vCard
    LocationMessage         *LocationMessage       // Localização
    LiveLocationMessage     *LiveLocationMessage   // Localização ao vivo
    ReactionMessage         *ReactionMessage       // Reação a mensagem
    ButtonsResponseMessage  *ButtonsResponseMessage
    ListMessage             *ListMessage
    ListResponseMessage     *ListResponseMessage
    ProductMessage          *ProductMessage
    OrderMessage            *OrderMessage
    PollCreationMessage     *PollCreationMessage    // Enquete
    PollUpdateMessage       *PollUpdateMessage
    // ... outros tipos menos comuns
}
```

## Texto Simples

```go
msg := &waE2E.Message{
    Conversation: proto.String("Olá, mundo!"),
}
```

## Texto com Preview de URL

```go
msg := &waE2E.Message{
    ExtendedTextMessage: &waE2E.ExtendedTextMessage{
        Text:       proto.String("Veja isso: https://exemplo.com"),
        MatchedText: proto.String("https://exemplo.com"),
        CanonicalURL: proto.String("https://exemplo.com"),
        Title:       proto.String("Título do Preview"),
        Description: proto.String("Descrição do link"),
        JPEGThumbnail: thumbnailBytes,
    },
}
```

## Imagem (Requer Upload Prévio)

```go
msg := &waE2E.Message{
    ImageMessage: &waE2E.ImageMessage{
        Caption:       proto.String("Legenda da imagem"),
        Mimetype:      proto.String("image/jpeg"),
        URL:           proto.String(uploadResp.URL),
        DirectPath:    proto.String(uploadResp.DirectPath),
        MediaKey:      uploadResp.MediaKey,
        FileEncSHA256: uploadResp.FileEncSHA256,
        FileSHA256:    uploadResp.FileSHA256,
        FileLength:    proto.Uint64(uint64(len(imgBytes))),
        JPEGThumbnail: thumbnailBytes, // Opcional
        Height:        proto.Uint32(1080),
        Width:         proto.Uint32(1920),
    },
}
```

## Vídeo

```go
msg := &waE2E.Message{
    VideoMessage: &waE2E.VideoMessage{
        Caption:       proto.String("Meu vídeo"),
        Mimetype:      proto.String("video/mp4"),
        URL:           proto.String(uploadResp.URL),
        DirectPath:    proto.String(uploadResp.DirectPath),
        MediaKey:      uploadResp.MediaKey,
        FileEncSHA256: uploadResp.FileEncSHA256,
        FileSHA256:    uploadResp.FileSHA256,
        FileLength:    proto.Uint64(uint64(len(videoBytes))),
        JPEGThumbnail: thumbnailBytes,
        Seconds:       proto.Uint32(30),
        Height:        proto.Uint32(1080),
        Width:         proto.Uint32(1920),
    },
}
```

## Áudio (Requer OGG/Opus)

```go
msg := &waE2E.Message{
    AudioMessage: &waE2E.AudioMessage{
        Mimetype:      proto.String("audio/ogg; codecs=opus"),
        URL:           proto.String(uploadResp.URL),
        DirectPath:    proto.String(uploadResp.DirectPath),
        MediaKey:      uploadResp.MediaKey,
        FileEncSHA256: uploadResp.FileEncSHA256,
        FileSHA256:    uploadResp.FileSHA256,
        FileLength:    proto.Uint64(uint64(len(audioBytes))),
        Seconds:       proto.Uint32(60),
        PTT:           proto.Bool(true), // true = áudio de voz, false = música
    },
}
```

## Documento

```go
msg := &waE2E.Message{
    DocumentMessage: &waE2E.DocumentMessage{
        Title:         proto.String("Relatório.pdf"),
        Mimetype:      proto.String("application/pdf"),
        URL:           proto.String(uploadResp.URL),
        DirectPath:    proto.String(uploadResp.DirectPath),
        MediaKey:      uploadResp.MediaKey,
        FileEncSHA256: uploadResp.FileEncSHA256,
        FileSHA256:    uploadResp.FileSHA256,
        FileLength:    proto.Uint64(uint64(len(docBytes))),
        JPEGThumbnail: thumbnailBytes,
        PageCount:     proto.Uint32(10),
    },
}
```

## Sticker (Requer WebP)

```go
msg := &waE2E.Message{
    StickerMessage: &waE2E.StickerMessage{
        Mimetype:      proto.String("image/webp"),
        URL:           proto.String(uploadResp.URL),
        DirectPath:    proto.String(uploadResp.DirectPath),
        MediaKey:      uploadResp.MediaKey,
        FileEncSHA256: uploadResp.FileEncSHA256,
        FileSHA256:    uploadResp.FileSHA256,
        FileLength:    proto.Uint64(uint64(len(stickerBytes))),
        PNGThumbnail:  thumbnailBytes,
        Animated:      proto.Bool(false),
    },
}
```

## Reação

```go
msg := &waE2E.Message{
    ReactionMessage: &waE2E.ReactionMessage{
        Key: &waE2E.MessageKey{
            RemoteJID: proto.String("5511999999999@s.whatsapp.net"),
            FromMe:    proto.Bool(true),
            ID:        proto.String("MENSAGEM_ORIGINAL_ID"),
        },
        Text:              proto.String("👍"),
        GroupingKey:       proto.String("👍"),
        SenderTimestampMS: proto.Int64(time.Now().UnixMilli()),
    },
}
```

## Enquete (Poll)

```go
msg := &waE2E.Message{
    PollCreationMessage: &waE2E.PollCreationMessage{
        Name: proto.String("Qual sua cor favorita?"),
        Options: []*waE2E.Option{
            {OptionName: proto.String("Azul")},
            {OptionName: proto.String("Vermelho")},
            {OptionName: proto.String("Verde")},
        },
        SelectableOptionsCount: proto.Uint32(1),
    },
}
```

## Localização

```go
msg := &waE2E.Message{
    LocationMessage: &waE2E.LocationMessage{
        DegreesLatitude:  proto.Double(-23.5505),
        DegreesLongitude: proto.Double(-46.6333),
        Name:             proto.String("São Paulo"),
        Address:          proto.String("Centro, SP"),
        JPEGThumbnail:    thumbnailBytes,
    },
}
```

## Contato

```go
msg := &waE2E.Message{
    ContactMessage: &waE2E.ContactMessage{
        DisplayName: proto.String("João Silva"),
        VCard:       proto.String("BEGIN:VCARD\nVERSION:3.0\nFN:João Silva\nTEL:+5511999999999\nEND:VCARD"),
    },
}
```

## Importante

- Sempre use `proto.String()`, `proto.Bool()`, `proto.Uint64()`, `proto.Double()` do pacote `google.golang.org/protobuf/proto` para apontadores.
- Para mídia, o `Upload()` **deve** ser chamado primeiro para obter `UploadResponse`.
- O campo `Mimetype` precisa corresponder ao tipo real do arquivo.
- Thumbnails (`JPEGThumbnail`, `PNGThumbnail`) são opcionais mas recomendados — melhoram a experiência do usuário.
