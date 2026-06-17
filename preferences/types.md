# Types Reference — go.mau.fi/whatsmeow

## 1. Client — Core & Lifecycle

```go
import "go.mau.fi/whatsmeow"

type Client struct {
    Store *store.Device
    Log   waLog.Logger

    EnableAutoReconnect             bool
    InitialAutoReconnect            bool
    AutoReconnectHook               func(error) bool
    AutoReconnectErrors             int
    LastSuccessfulConnect           time.Time
    SynchronousAck                  bool
    EnableDecryptedEventBuffer      bool
    DisableLoginAutoReconnect       bool
    EmitAppStateEventsOnFullSync    bool
    AppStateDebugLogs               bool
    AutomaticMessageRerequestFromPhone bool
    ManualHistorySyncDownload       bool
    DisableManualHistorySyncReceipt bool
    GetMessageForRetry              func(requester, to types.JID, id types.MessageID) *waE2E.Message
    PreRetryCallback                func(receipt *events.Receipt, id types.MessageID, retryCount int, msg *waE2E.Message) bool
    UseRetryMessageStore            bool
    PrePairCallback                 func(jid types.JID, platform, businessName string) bool
    GetClientPayload                func() *waWa6.ClientPayload
    QRClientType                    PairClientType
    AutoTrustIdentity               bool
    ErrorOnSubscribePresenceWithoutToken bool
    SendReportingTokens             bool
    BackgroundEventCtx              context.Context
    MessengerConfig                 *MessengerConfig
    RefreshCAT                      func(context.Context) error
}

func NewClient(deviceStore *store.Device, log waLog.Logger) *Client

// Conexão
func (cli *Client) Connect() error
func (cli *Client) ConnectContext(ctx context.Context) error
func (cli *Client) Disconnect()
func (cli *Client) IsConnected() bool
func (cli *Client) IsLoggedIn() bool
func (cli *Client) ResetConnection()
func (cli *Client) WaitForConnection(timeout time.Duration) bool

// Logout
func (cli *Client) Logout(ctx context.Context) error
```

## 2. Pareamento

```go
// QR Code (deve ser chamado ANTES do Connect())
func (cli *Client) GetQRChannel(ctx context.Context) (<-chan QRChannelItem, error)

// Pairing Code (código de 8 dígitos)
func (cli *Client) PairPhone(
    ctx context.Context,
    phone string,
    showPushNotification bool,
    clientType PairClientType,      // Ex: PairClientAndroid ("e")
    clientDisplayName string,       // Formato: "Browser (OS)", ex: "Chrome (Linux)"
) (string, error)

type PairClientType string

const (
    PairClientUnknown        PairClientType = "0"
    PairClientChrome         PairClientType = "1"
    PairClientEdge           PairClientType = "2"
    PairClientFirefox        PairClientType = "3"
    PairClientIE             PairClientType = "4"
    PairClientOpera          PairClientType = "5"
    PairClientSafari         PairClientType = "6"
    PairClientElectron       PairClientType = "7"
    PairClientUWP            PairClientType = "8"
    PairClientOtherWebClient PairClientType = "9"
    PairClientMacOS          PairClientType = "c"
    PairClientAndroid        PairClientType = "e"
)

type QRChannelItem struct {
    Event   string        // "code", "error", "success", "timeout", etc.
    Error   error
    Code    string        // QR code data (quando Event == "code")
    Timeout time.Duration // tempo até próximo QR
}

// Itens especiais do canal QR:
var QRChannelSuccess = QRChannelItem{Event: "success"}
var QRChannelTimeout = QRChannelItem{Event: "timeout"}
var QRChannelErrUnexpectedEvent = QRChannelItem{Event: "err-unexpected-state"}
var QRChannelClientOutdated = QRChannelItem{Event: "err-client-outdated"}
var QRChannelScannedWithoutMultidevice = QRChannelItem{Event: "err-scanned-without-multidevice"}
```

## 3. Mensageria (Outbound)

### Tipos Base

```go
import (
    "go.mau.fi/whatsmeow/types"
    waE2E "go.mau.fi/whatsmeow/proto/waE2E"
)

// JID — Jabber ID
type JID struct {
    User   string
    Server string
    Device uint16
    AD     bool
}

func types.ParseJID(s string) (JID, error)
func types.NewJID(user, server string) JID

type SendResponse struct {
    Timestamp    time.Time
    ID           types.MessageID
    ServerID     types.MessageServerID   // Apenas para newsletters
    DebugTimings MessageDebugTimings
    Sender       types.JID
}

type SendRequestExtra struct {
    ID              types.MessageID   // Opcional — ID customizado
    InlineBotJID    types.JID         // JID do bot (opcional)
    Peer            bool              // Mensagem peer-to-peer
    Timeout         time.Duration     // Default 75s, negativo = sem timeout
    MediaHandle     string            // Handle de mídia para newsletters
    Meta            *types.MsgMetaInfo
    AdditionalNodes *[]waBinary.Node
}
```

### Envio de Mensagens

```go
// Envio principal
func (cli *Client) SendMessage(
    ctx context.Context,
    to types.JID,
    message *waE2E.Message,
    extra ...SendRequestExtra,
) (resp SendResponse, err error)

// Mensagem peer-to-peer (protocolo interno)
func (cli *Client) SendPeerMessage(
    ctx context.Context,
    message *waE2E.Message,
) (SendResponse, error)

// Builders
func (cli *Client) BuildMessageKey(chat, sender types.JID, id types.MessageID) *waCommon.MessageKey
func (cli *Client) BuildReaction(chat, sender types.JID, id types.MessageID, reaction string) *waE2E.Message
func (cli *Client) BuildEdit(chat types.JID, id types.MessageID, newContent *waE2E.Message) *waE2E.Message
func (cli *Client) BuildRevoke(chat, sender types.JID, id types.MessageID) *waE2E.Message
func (cli *Client) BuildPollCreation(name string, optionNames []string, selectableOptionCount int) *waE2E.Message
func (cli *Client) BuildPollVote(ctx context.Context, pollInfo *types.MessageInfo, optionNames []string) (*waE2E.Message, error)
func (cli *Client) BuildHistorySyncRequest(lastKnownMessageInfo *types.MessageInfo, count int) *waE2E.Message
func (cli *Client) BuildUnavailableMessageRequest(chat, sender types.JID, id string) *waE2E.Message

// ID de mensagem
func (cli *Client) GenerateMessageID() types.MessageID
```

### Mídia — Upload

```go
type MediaType string

const (
    MediaImage         MediaType = "WhatsApp Image Keys"
    MediaVideo         MediaType = "WhatsApp Video Keys"
    MediaAudio         MediaType = "WhatsApp Audio Keys"
    MediaDocument      MediaType = "WhatsApp Document Keys"
    MediaHistory       MediaType = "WhatsApp History Keys"
    MediaAppState      MediaType = "WhatsApp App State Keys"
    MediaStickerPack   MediaType = "WhatsApp Sticker Pack Keys"
    MediaLinkThumbnail MediaType = "WhatsApp Link Thumbnail Keys"
)

type UploadResponse struct {
    URL           string `json:"url"`
    DirectPath    string `json:"direct_path"`
    Handle        string `json:"handle"`
    ObjectID      string `json:"object_id"`
    MediaKey      []byte `json:"-"`
    FileEncSHA256 []byte `json:"-"`
    FileSHA256    []byte `json:"-"`
    FileLength    uint64 `json:"-"`
}

// Upload padrão
func (cli *Client) Upload(ctx context.Context, plaintext []byte, appInfo MediaType) (resp UploadResponse, err error)

// Upload a partir de io.Reader (requer arquivo temporário)
func (cli *Client) UploadReader(ctx context.Context, plaintext io.Reader, tempFile io.ReadWriteSeeker, appInfo MediaType) (resp UploadResponse, err error)

// Upload para newsletters (sem criptografia)
func (cli *Client) UploadNewsletter(ctx context.Context, data []byte, appInfo MediaType) (resp UploadResponse, err error)
func (cli *Client) UploadNewsletterReader(ctx context.Context, data io.ReadSeeker, appInfo MediaType) (resp UploadResponse, err error)
```

### Mídia — Download

```go
type DownloadableMessage interface {
    GetDirectPath() string
    GetMediaKey() []byte
    GetFileSHA256() []byte
    GetFileEncSHA256() []byte
}

type DownloadableThumbnail interface {
    proto.Message
    GetThumbnailDirectPath() string
    GetThumbnailSHA256() []byte
    GetThumbnailEncSHA256() []byte
    GetMediaKey() []byte
}

// Download de mídia (ImageMessage, VideoMessage, AudioMessage, DocumentMessage, StickerMessage)
func (cli *Client) Download(ctx context.Context, msg DownloadableMessage) ([]byte, error)
func (cli *Client) DownloadToFile(ctx context.Context, msg DownloadableMessage, file File) error

// Download de thumbnail (link preview)
func (cli *Client) DownloadThumbnail(ctx context.Context, msg DownloadableThumbnail) ([]byte, error)

// Download por caminho direto
func (cli *Client) DownloadMediaWithPath(ctx context.Context, directPath string, encFileHash, fileHash, mediaKey []byte, mediaType MediaType, mmsType string, allowNoHash bool) ([]byte, error)
func (cli *Client) DownloadMediaWithPathToFile(...) error

// Download de history sync
func (cli *Client) DownloadHistorySync(ctx context.Context, notif *waE2E.HistorySyncNotification, synchronousStorage bool) (*waHistorySync.HistorySync, error)

// Deletar mídia do servidor
func (cli *Client) DeleteMedia(ctx context.Context, appInfo MediaType, directPath string, encFileHash []byte, encHandle string) error

// Identificar MediaType de uma mensagem
func GetMediaType(msg DownloadableMessage) MediaType
```

## 4. Eventos (Inbound)

```go
import "go.mau.fi/whatsmeow/types/events"

type EventHandler func(evt any)

// Handler com retorno bool (true = mensagem já processada)
type EventHandlerWithSuccessStatus func(evt any) bool

func (cli *Client) AddEventHandler(handler EventHandler) uint32
func (cli *Client) AddEventHandlerWithSuccessStatus(handler EventHandlerWithSuccessStatus) uint32
func (cli *Client) RemoveEventHandler(id uint32) bool
func (cli *Client) RemoveEventHandlers()

// Eventos principais:
// *events.Message         — nova mensagem
// *events.Receipt         — confirmação de entrega/leitura
// *events.Connected       — socket conectado
// *events.Disconnected    — socket desconectado (Reason, IsLoggedOut)
// *events.HistorySync     — sincronização de histórico (CUIDADO: OOM)
// *events.Presence        — presença de usuário
// *events.Call            — chamada recebida
// *events.IdentityChange  — mudança de identidade
// *events.MediaRetry      — resultado de retry de mídia
// *events.PairError       — erro de pareamento
// *events.LoggedOut       — logout forçado pelo celular
// *events.QR              — QR code para escaneamento
// *events.PrivacySettings — mudança de privacidade
// *events.GroupInfo       — mudança em grupo
// *events.JoinedGroup     — entrou em grupo
// *events.Blocklist       — blocklist alterada
// *events.Newsletter      — atualização de newsletter
```

## 5. Grupos

```go
type ParticipantChange string
const (
    ParticipantChangeAdd     ParticipantChange = "add"
    ParticipantChangeRemove  ParticipantChange = "remove"
    ParticipantChangePromote ParticipantChange = "promote"
    ParticipantChangeDemote  ParticipantChange = "demote"
)

type ParticipantRequestChange string
const (
    ParticipantChangeApprove ParticipantRequestChange = "approve"
    ParticipantChangeReject  ParticipantRequestChange = "reject"
)

type ReqCreateGroup struct {
    Name         string
    Participants []types.JID
    CreateKey    types.MessageID
    types.GroupEphemeral
    types.GroupAnnounce
    types.GroupLocked
    types.GroupMembershipApprovalMode
    types.GroupParent            // Set true para criar comunidade
    types.GroupLinkedParent      // Set para criar grupo dentro de comunidade
}

func (cli *Client) CreateGroup(ctx context.Context, req ReqCreateGroup) (*types.GroupInfo, error)
func (cli *Client) LeaveGroup(ctx context.Context, jid types.JID) error
func (cli *Client) GetGroupInfo(ctx context.Context, jid types.JID) (*types.GroupInfo, error)
func (cli *Client) GetJoinedGroups(ctx context.Context) ([]*types.GroupInfo, error)
func (cli *Client) GetGroupInviteLink(ctx context.Context, jid types.JID, reset bool) (string, error)
func (cli *Client) GetGroupInfoFromLink(ctx context.Context, code string) (*types.GroupInfo, error)
func (cli *Client) JoinGroupWithLink(ctx context.Context, code string) (types.JID, error)
func (cli *Client) JoinGroupWithInvite(ctx context.Context, jid, inviter types.JID, code string, expiration int64) error
func (cli *Client) UpdateGroupParticipants(ctx context.Context, jid types.JID, participantChanges []types.JID, action ParticipantChange) ([]types.GroupParticipant, error)
func (cli *Client) UpdateGroupRequestParticipants(ctx context.Context, jid types.JID, participantChanges []types.JID, action ParticipantRequestChange) ([]types.GroupParticipant, error)
func (cli *Client) SetGroupName(ctx context.Context, jid types.JID, name string) error
func (cli *Client) SetGroupPhoto(ctx context.Context, jid types.JID, avatar []byte) (string, error)
func (cli *Client) SetGroupDescription(ctx context.Context, jid types.JID, description string) error
func (cli *Client) SetGroupAnnounce(ctx context.Context, jid types.JID, announce bool) error
func (cli *Client) SetGroupLocked(ctx context.Context, jid types.JID, locked bool) error
func (cli *Client) SetGroupJoinApprovalMode(ctx context.Context, jid types.JID, mode bool) error
func (cli *Client) SetGroupMemberAddMode(ctx context.Context, jid types.JID, mode types.GroupMemberAddMode) error
func (cli *Client) GetGroupRequestParticipants(ctx context.Context, jid types.JID) ([]types.GroupParticipantRequest, error)
func (cli *Client) LinkGroup(ctx context.Context, parent, child types.JID) error
func (cli *Client) UnlinkGroup(ctx context.Context, parent, child types.JID) error
func (cli *Client) GetSubGroups(ctx context.Context, community types.JID) ([]*types.GroupLinkTarget, error)
func (cli *Client) GetLinkedGroupsParticipants(ctx context.Context, community types.JID) ([]types.JID, error)
```

## 6. Usuários e Contatos

```go
func (cli *Client) IsOnWhatsApp(ctx context.Context, phones []string) ([]types.IsOnWhatsAppResponse, error)
func (cli *Client) GetUserInfo(ctx context.Context, jids []types.JID) (map[types.JID]types.UserInfo, error)
func (cli *Client) GetUserDevices(ctx context.Context, jids []types.JID) ([]types.JID, error)
func (cli *Client) GetProfilePictureInfo(ctx context.Context, jid types.JID, params *GetProfilePictureParams) (*types.ProfilePictureInfo, error)
func (cli *Client) GetBusinessProfile(ctx context.Context, jid types.JID) (*types.BusinessProfile, error)

type GetProfilePictureParams struct {
    Preview     bool
    ExistingID  string
    IsCommunity bool
    CommonGID   types.JID
    InviteCode  string
    PersonaID   string
}

func (cli *Client) GetBlocklist(ctx context.Context) (*types.Blocklist, error)
func (cli *Client) UpdateBlocklist(ctx context.Context, jid types.JID, action events.BlocklistChangeAction) (*types.Blocklist, error)
```

## 7. Presença e Privacidade

```go
func (cli *Client) SendPresence(ctx context.Context, state types.Presence) error
func (cli *Client) SendChatPresence(ctx context.Context, jid types.JID, state types.ChatPresence, media types.ChatPresenceMedia) error
func (cli *Client) SubscribePresence(ctx context.Context, jid types.JID) error
func (cli *Client) MarkRead(ctx context.Context, ids []types.MessageID, timestamp time.Time, chat, sender types.JID, receiptTypeExtra ...types.ReceiptType) error
func (cli *Client) GetPrivacySettings(ctx context.Context) (settings types.PrivacySettings)
func (cli *Client) SetPrivacySetting(ctx context.Context, name types.PrivacySettingType, value types.PrivacySetting) (settings types.PrivacySettings, err error)
func (cli *Client) TryFetchPrivacySettings(ctx context.Context, ignoreCache bool) (*types.PrivacySettings, error)
func (cli *Client) SetForceActiveDeliveryReceipts(active bool)
func (cli *Client) SetStatusMessage(ctx context.Context, msg string) error
func (cli *Client) GetStatusPrivacy(ctx context.Context) ([]types.StatusPrivacy, error)
```

## 8. Mensagens Temporárias

```go
const (
    DisappearingTimerOff     = time.Duration(0)
    DisappearingTimer24Hours = 24 * time.Hour
    DisappearingTimer7Days   = 7 * 24 * time.Hour
    DisappearingTimer90Days  = 90 * 24 * time.Hour
)

func (cli *Client) SetDisappearingTimer(ctx context.Context, chat types.JID, timer time.Duration, settingTS time.Time) error
func (cli *Client) SetDefaultDisappearingTimer(ctx context.Context, timer time.Duration) error
```

## 9. Newsletters (Canais)

```go
type CreateNewsletterParams struct {
    Name        string
    Description string
    Picture     []byte
}

type GetNewsletterMessagesParams struct {
    Count  int
    Before types.MessageServerID
}

type GetNewsletterUpdatesParams struct {
    Count int
    Since time.Time
    After types.MessageServerID
}

func (cli *Client) CreateNewsletter(ctx context.Context, params CreateNewsletterParams) (*types.NewsletterMetadata, error)
func (cli *Client) GetNewsletterInfo(ctx context.Context, jid types.JID) (*types.NewsletterMetadata, error)
func (cli *Client) GetNewsletterInfoWithInvite(ctx context.Context, key string) (*types.NewsletterMetadata, error)
func (cli *Client) GetSubscribedNewsletters(ctx context.Context) ([]*types.NewsletterMetadata, error)
func (cli *Client) FollowNewsletter(ctx context.Context, jid types.JID) error
func (cli *Client) UnfollowNewsletter(ctx context.Context, jid types.JID) error
func (cli *Client) GetNewsletterMessages(ctx context.Context, jid types.JID, params *GetNewsletterMessagesParams) ([]*types.NewsletterMessage, error)
func (cli *Client) GetNewsletterMessageUpdates(ctx context.Context, jid types.JID, params *GetNewsletterUpdatesParams) ([]*types.NewsletterMessage, error)
func (cli *Client) NewsletterMarkViewed(ctx context.Context, jid types.JID, serverIDs []types.MessageServerID) error
func (cli *Client) NewsletterSendReaction(ctx context.Context, jid types.JID, serverID types.MessageServerID, reaction string, messageID types.MessageID) error
func (cli *Client) NewsletterSubscribeLiveUpdates(ctx context.Context, jid types.JID) (time.Duration, error)
func (cli *Client) NewsletterToggleMute(ctx context.Context, jid types.JID, mute bool) error
```

## 10. Criptografia e Descriptografia

```go
type MsgSecretType string
const (
    EncSecretPollVote      MsgSecretType = "Poll Vote"
    EncSecretReaction      MsgSecretType = "Enc Reaction"
    EncSecretComment       MsgSecretType = "Enc Comment"
    EncSecretReportToken   MsgSecretType = "Report Token"
    EncSecretEventResponse MsgSecretType = "Event Response"
    EncSecretEventEdit     MsgSecretType = "Event Edit"
    EncSecretMessageEdit   MsgSecretType = "Message Edit"
    EncSecretPollEdit      MsgSecretType = "Poll Edit"
    EncSecretPollAddOption MsgSecretType = "Poll Add Option"
    EncSecretBotMsg        MsgSecretType = "Bot Message"
)

func (cli *Client) DecryptPollVote(ctx context.Context, vote *events.Message) (*waE2E.PollVoteMessage, error)
func (cli *Client) DecryptReaction(ctx context.Context, reaction *events.Message) (*waE2E.ReactionMessage, error)
func (cli *Client) DecryptComment(ctx context.Context, comment *events.Message) (*waE2E.Message, error)
func (cli *Client) EncryptPollVote(ctx context.Context, pollInfo *types.MessageInfo, vote *waE2E.PollVoteMessage) (*waE2E.PollUpdateMessage, error)
func (cli *Client) EncryptReaction(ctx context.Context, rootMsgInfo *types.MessageInfo, reaction *waE2E.ReactionMessage) (*waE2E.EncReactionMessage, error)
func (cli *Client) EncryptComment(ctx context.Context, rootMsgInfo *types.MessageInfo, comment *waE2E.Message) (*waE2E.Message, error)
func (cli *Client) DecryptSecretEncryptedMessage(ctx context.Context, evt *events.Message) (*waE2E.Message, error)

// Media retry
func DecryptMediaRetryNotification(evt *events.MediaRetry, mediaKey []byte) (*waMmsRetry.MediaRetryNotification, error)
func (cli *Client) SendMediaRetryReceipt(ctx context.Context, message *types.MessageInfo, mediaKey []byte) error
func (cli *Client) SendHistorySyncServerErrorReceipt(ctx context.Context, msgID types.MessageID, mediaKey []byte) error
```

## 11. App State

```go
func (cli *Client) FetchAppState(ctx context.Context, name appstate.WAPatchName, fullSync, onlyIfNotSynced bool) error
func (cli *Client) SendAppState(ctx context.Context, patch appstate.PatchInfo) error
func BuildAppStateRecoveryRequest(collection appstate.WAPatchName) *waE2E.Message
func BuildFatalAppStateExceptionNotification(collections ...appstate.WAPatchName) *waE2E.Message
```

## 12. Proxy e Rede

```go
type Proxy = func(*http.Request) (*url.URL, error)

type SetProxyOptions struct {
    NoWebsocket bool
    OnlyLogin   bool
    NoMedia     bool
}

func (cli *Client) SetProxy(proxy Proxy, opts ...SetProxyOptions)
func (cli *Client) SetProxyAddress(addr string, opts ...SetProxyOptions) error
func (cli *Client) SetSOCKSProxy(px proxy.Dialer, opts ...SetProxyOptions)
func (cli *Client) SetMediaHTTPClient(h *http.Client)
func (cli *Client) SetPreLoginHTTPClient(h *http.Client)
func (cli *Client) SetWebsocketHTTPClient(h *http.Client)
```

## 13. Utilitários

```go
// PreKeys
const WantedPreKeyCount = 50
const MinPreKeyCount = 5

// Links
const InviteLinkPrefix = "https://chat.whatsapp.com/"
const BusinessMessageLinkPrefix = "https://wa.me/message/"
const ContactQRLinkPrefix = "https://wa.me/qr/"
const NewsletterLinkPrefix = "https://whatsapp.com/channel/"

// Tempo de edição
const EditWindow = 20 * time.Minute

// Resolver links
func (cli *Client) ResolveBusinessMessageLink(ctx context.Context, code string) (*types.BusinessMessageLinkTarget, error)
func (cli *Client) ResolveContactQRLink(ctx context.Context, code string) (*types.ContactQRLinkTarget, error)
func (cli *Client) GetContactQRLink(ctx context.Context, revoke bool) (string, error)

// Push notification
type PushConfig interface { GetPushConfigAttrs() waBinary.Attrs }
func (cli *Client) RegisterForPushNotifications(ctx context.Context, pc PushConfig) error
func (cli *Client) GetServerPushNotificationConfig(ctx context.Context) (*waBinary.Node, error)

// Chamadas
func (cli *Client) RejectCall(ctx context.Context, callFrom types.JID, callID string) error

// Admin group
func (cli *Client) AcceptTOSNotice(ctx context.Context, noticeID, stage string) error
func (cli *Client) SetPassive(ctx context.Context, passive bool) error

// Mensagens do WhatsApp
func (cli *Client) ParseWebMessage(chatJID types.JID, webMsg *waWeb.WebMessageInfo) (*events.Message, error)
func (cli *Client) SendProtocolMessageReceipt(ctx context.Context, id types.MessageID, msgType types.ReceiptType) error
func HashPollOptions(optionNames []string) [][]byte
func ParseDisappearingTimerString(val string) (time.Duration, bool)
func GetLatestVersion(ctx context.Context, httpClient *http.Client) (*store.WAVersionContainer, error)
```

## 14. Interfaces e Tipos de Suporte

```go
type File interface {
    io.Reader
    io.Writer
    io.Seeker
    io.ReaderAt
    io.WriterAt
    Truncate(size int64) error
    Stat() (os.FileInfo, error)
}

type MediaConn struct {
    Auth       string
    AuthTTL    int
    TTL        int
    MaxBuckets int
    FetchedAt  time.Time
    Hosts      []MediaConnHost
}

type MediaConnHost struct {
    Hostname string
}

type MessageDebugTimings struct {
    LIDFetch, Queue, Marshal, GetParticipants time.Duration
    GetDevices, GroupEncrypt, PeerEncrypt     time.Duration
    Send, Resp, Retry                         time.Duration
}

type UsyncQueryExtras struct {
    BotListInfo []types.BotListInfo
}
```

## 15. Erros

```go
var (
    ErrClientIsNil          = errors.New("client is nil")
    ErrNoSession            = errors.New("can't encrypt message for device: no signal session established")
    ErrIQTimedOut           = errors.New("info query timed out")
    ErrNotConnected         = errors.New("websocket not connected")
    ErrNotLoggedIn          = errors.New("the store doesn't contain a device JID")
    ErrAlreadyConnected     = errors.New("websocket is already connected")
    ErrNotInGroup           = errors.New("you're not participating in that group")
    ErrGroupNotFound        = errors.New("that group does not exist")
    ErrGroupInviteLinkUnauthorized = errors.New("you don't have the permission to get the group's invite link")
    ErrProfilePictureUnauthorized  = errors.New("the user has hidden their profile picture from you")
    ErrProfilePictureNotSet        = errors.New("that user or group does not have a profile picture")
    ErrMediaDownloadFailedWith403  = DownloadHTTPError{Response: &http.Response{StatusCode: 403}}
    ErrMediaDownloadFailedWith404  = DownloadHTTPError{Response: &http.Response{StatusCode: 404}}
    ErrInvalidImageFormat   = errors.New("the given data is not a valid image")
    ErrInvalidDisappearingTimer = errors.New("invalid disappearing timer provided")
    ErrPhoneNumberTooShort  = errors.New("phone number too short")
    ErrPhoneNumberIsNotInternational = errors.New("international phone number required")
)

type IQError struct {
    Code      int
    Text      string
    ErrorNode *waBinary.Node
    RawNode   *waBinary.Node
}

type DisconnectedError struct {
    Action string
    Node   *waBinary.Node
}

type DownloadHTTPError struct { *http.Response }

type PairDatabaseError struct {
    Message string
    DBErr   error
}

type PairProtoError struct {
    Message  string
    ProtoErr error
}
```

## 16. Store (SQL)

```go
import "go.mau.fi/whatsmeow/store/sqlstore"

type Container struct{}

func New(driver, uri string, log waLog.Logger) (*Container, error)
func (c *Container) GetFirstDevice() (*store.Device, error)
func (c *Container) GetAllDevices() ([]*store.Device, error)
func (c *Container) GetDevice(jid types.JID) (*store.Device, error)
```

## 17. JID Suffixes

| Tipo       | Server              | Exemplo                              |
|------------|---------------------|--------------------------------------|
| Contato    | `s.whatsapp.net`    | `5511999999999@s.whatsapp.net`      |
| Grupo      | `g.us`              | `1234567890-123456@g.us`            |
| Broadcast  | `broadcast`         | `1234567890@broadcast`              |
| Newsletter | `newsletter`        | `1234567890@newsletter`             |
| Status     | `s.whatsapp.net`    | `status@broadcast` (broadcast)       |
