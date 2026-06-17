package whatsmeow_scripts

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
)

// DownloadMediaFromMessage baixa a mídia de uma mensagem recebida.
// Suporta ImageMessage, VideoMessage, AudioMessage, DocumentMessage, StickerMessage.
func DownloadMediaFromMessage(ctx context.Context, client *whatsmeow.Client, evt *events.Message) ([]byte, error) {
	msg := evt.Message

	switch {
	case msg.GetImageMessage() != nil:
		return client.Download(ctx, msg.GetImageMessage())
	case msg.GetVideoMessage() != nil:
		return client.Download(ctx, msg.GetVideoMessage())
	case msg.GetAudioMessage() != nil:
		return client.Download(ctx, msg.GetAudioMessage())
	case msg.GetDocumentMessage() != nil:
		return client.Download(ctx, msg.GetDocumentMessage())
	case msg.GetStickerMessage() != nil:
		return client.Download(ctx, msg.GetStickerMessage())
	default:
		return nil, fmt.Errorf("message has no downloadable media")
	}
}

// GetMediaTypeFromMessage retorna o MediaType da mensagem.
func GetMediaTypeFromMessage(msg *waE2E.Message) whatsmeow.MediaType {
	switch {
	case msg.GetImageMessage() != nil:
		return whatsmeow.MediaImage
	case msg.GetVideoMessage() != nil:
		return whatsmeow.MediaVideo
	case msg.GetAudioMessage() != nil:
		return whatsmeow.MediaAudio
	case msg.GetDocumentMessage() != nil:
		return whatsmeow.MediaDocument
	default:
		return ""
	}
}
