package whatsmeow_scripts

import (
	"context"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// MarkAsRead marca uma ou mais mensagens como lidas.
// Em grupos, senderJID é o JID de quem enviou a mensagem.
// Em DMs, senderJID é o mesmo que chatJID.
func MarkAsRead(ctx context.Context, client *whatsmeow.Client, evt *events.Message) error {
	return client.MarkRead(
		ctx,
		[]types.MessageID{evt.Info.ID},
		evt.Info.Timestamp,
		evt.Info.Chat,
		evt.Info.Sender,
	)
}

// MarkMultipleAsRead marca múltiplas mensagens como lidas de uma vez.
// Todas as mensagens devem ser do mesmo remetente.
func MarkMultipleAsRead(ctx context.Context, client *whatsmeow.Client, ids []types.MessageID, chat, sender types.JID, ts time.Time) error {
	return client.MarkRead(ctx, ids, ts, chat, sender)
}

// SetOnline marca o cliente como online no WhatsApp.
// Deve ser chamado ao conectar para que o pushname seja registrado.
func SetOnline(ctx context.Context, client *whatsmeow.Client) error {
	return client.SendPresence(ctx, types.PresenceAvailable)
}

// SetOffline marca o cliente como offline.
func SetOffline(ctx context.Context, client *whatsmeow.Client) error {
	return client.SendPresence(ctx, types.PresenceUnavailable)
}

// SendTyping envia indicador de digitação para um chat.
func SendTyping(ctx context.Context, client *whatsmeow.Client, jid types.JID) error {
	return client.SendChatPresence(ctx, jid, types.ChatPresenceComposing, types.ChatPresenceMediaText)
}

// StopTyping para o indicador de digitação.
func StopTyping(ctx context.Context, client *whatsmeow.Client, jid types.JID) error {
	return client.SendChatPresence(ctx, jid, types.ChatPresencePaused, types.ChatPresenceMediaText)
}
