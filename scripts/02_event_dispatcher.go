package whatsmeow_scripts

import (
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
)

// EventDispatcher usa um channel para não bloquear a goroutine do whatsmeow
type EventDispatcher struct {
	client    *whatsmeow.Client
	eventChan chan any
}

func NewEventDispatcher(client *whatsmeow.Client) *EventDispatcher {
	dispatcher := &EventDispatcher{
		client:    client,
		eventChan: make(chan any, 1000), // Buffer de 1000 eventos
	}

	// Registra o handler principal
	client.AddEventHandler(dispatcher.rawHandler)

	// Inicia o worker que vai processar os eventos em background
	go dispatcher.processEvents()

	return dispatcher
}

// rawHandler roda na goroutine do whatsmeow. DEVE SER RÁPIDO.
func (d *EventDispatcher) rawHandler(evt any) {
	select {
	case d.eventChan <- evt:
		// Evento enfileirado com sucesso
	default:
		// Buffer cheio! Aqui você deve logar um erro crítico ou usar uma DLQ.
		// Nunca use um send bloqueante (d.eventChan <- evt) sem o select.
	}
}

// processEvents roda em sua própria goroutine. Aqui você pode fazer chamadas lentas.
func (d *EventDispatcher) processEvents() {
	for evt := range d.eventChan {
		switch v := evt.(type) {
		case *events.Message:
			// Ignorar mensagens enviadas por nós mesmos
			if v.Info.IsFromMe {
				continue
			}
			// Aqui você converte o v.Message (waE2E) para seu DTO JSON
			// e envia para o Webhook ou RabbitMQ.

		case *events.Receipt:
			// Confirmações de leitura

		case *events.HistorySync:
			// CUIDADO: Isso pode ser gigante. Processe com cuidado.
		}
	}
}
