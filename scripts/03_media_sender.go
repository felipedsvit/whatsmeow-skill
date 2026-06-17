package whatsmeow_scripts

import (
	"context"
	"io"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

// SendImage baixa uma imagem da web, faz upload pro WhatsApp e envia a mensagem
func SendImage(ctx context.Context, client *whatsmeow.Client, to types.JID, imageURL string, caption string) error {
	// 1. Baixar a imagem (Fora do whatsmeow) com cliente HTTP configurado
	resp, err := httpClient.Get(imageURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	imgBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// 2. Fazer Upload para os servidores da Meta via whatsmeow
	uploadResp, err := client.Upload(ctx, imgBytes, whatsmeow.MediaImage)
	if err != nil {
		return err
	}

	// 3. Construir o Protobuf waE2E
	msg := &waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String("image/jpeg"), // Idealmente, detecte o mimetype real
			URL:           proto.String(uploadResp.URL),
			DirectPath:    proto.String(uploadResp.DirectPath),
			MediaKey:      uploadResp.MediaKey,
			FileEncSHA256: uploadResp.FileEncSHA256,
			FileSHA256:    uploadResp.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(imgBytes))),
		},
	}

	// 4. Enviar a mensagem
	_, err = client.SendMessage(ctx, to, msg)
	return err
}
