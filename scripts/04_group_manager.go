package whatsmeow_scripts

import (
	"context"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// CreateDemoGroup cria um grupo com participantes e retorna o GroupInfo
func CreateDemoGroup(ctx context.Context, client *whatsmeow.Client, name string, participants []types.JID) (*types.GroupInfo, error) {
	return client.CreateGroup(ctx, whatsmeow.ReqCreateGroup{
		Name:         name,
		Participants: participants,
	})
}

// AddMembers adiciona participantes a um grupo existente
func AddMembers(ctx context.Context, client *whatsmeow.Client, groupJID types.JID, members []types.JID) ([]types.GroupParticipant, error) {
	return client.UpdateGroupParticipants(ctx, groupJID, members, whatsmeow.ParticipantChangeAdd)
}

// RemoveMembers remove participantes de um grupo
func RemoveMembers(ctx context.Context, client *whatsmeow.Client, groupJID types.JID, members []types.JID) ([]types.GroupParticipant, error) {
	return client.UpdateGroupParticipants(ctx, groupJID, members, whatsmeow.ParticipantChangeRemove)
}

// PromoteToAdmin promove participantes a admin do grupo
func PromoteToAdmin(ctx context.Context, client *whatsmeow.Client, groupJID types.JID, members []types.JID) ([]types.GroupParticipant, error) {
	return client.UpdateGroupParticipants(ctx, groupJID, members, whatsmeow.ParticipantChangePromote)
}

// DemoteFromAdmin rebaixa admins a membros comuns
func DemoteFromAdmin(ctx context.Context, client *whatsmeow.Client, groupJID types.JID, members []types.JID) ([]types.GroupParticipant, error) {
	return client.UpdateGroupParticipants(ctx, groupJID, members, whatsmeow.ParticipantChangeDemote)
}

// GetGroupInfo obtém informações atualizadas do grupo
func GetGroupInfo(ctx context.Context, client *whatsmeow.Client, groupJID types.JID) (*types.GroupInfo, error) {
	return client.GetGroupInfo(ctx, groupJID)
}
