package whatsmeow_scripts

import (
	"context"
	"fmt"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// InitEngine demonstra como conectar ao banco e inicializar o device
func InitEngine(dbURI string) (*whatsmeow.Client, error) {
	dbLog := waLog.Stdout("Database", "DEBUG", true)

	// 1. Inicializa o Store (Obrigatório para gerenciar chaves de criptografia)
	container, err := sqlstore.New("postgres", dbURI, dbLog)
	if err != nil {
		return nil, err
	}

	// 2. Pega o primeiro device (ou cria um novo se não existir)
	deviceStore, err := container.GetFirstDevice()
	if err != nil {
		return nil, err
	}

	// 3. Cria o Client
	clientLog := waLog.Stdout("Client", "DEBUG", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)

	// 4. Auto reconnect (recomendado)
	client.EnableAutoReconnect = true
	client.AutoTrustIdentity = true

	return client, nil
}

// PairWithCode demonstra o pareamento moderno sem QR Code
func PairWithCode(client *whatsmeow.Client, phoneNumber string) error {
	// Conecta o socket primeiro
	if err := client.Connect(); err != nil {
		return err
	}

	// Solicita o código de pareamento (Pairing Code) com timeout de 30s
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	code, err := client.PairPhone(
		ctx,
		phoneNumber,
		true,
		whatsmeow.PairClientAndroid,
		"Chrome (Linux)",
	)
	if err != nil {
		return err
	}

	fmt.Printf("CÓDIGO DE PAREAMENTO: %s\n", code)
	// O usuário deve digitar este código no WhatsApp do celular
	return nil
}
