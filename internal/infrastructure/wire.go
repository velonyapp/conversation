package infrastructure

import (
	"github.com/velonyapp/conversation/internal/infrastructure/data/mysql"
	"github.com/velonyapp/conversation/internal/infrastructure/messaging/protobuf"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	mysql.NewConnection,
	mysql.NewUnitOfWork,
	mysql.NewConversationRepo,
	mysql.NewUserRepo,
	mysql.NewAgentRepo,
	mysql.NewConversationUserRepo,
	mysql.NewConversationAgentRepo,
	mysql.NewConversationInviteRepo,
	mysql.NewMessageRepo,
	mysql.NewConversationQuery,
	mysql.NewConversationUserQuery,
	mysql.NewConversationAgentQuery,
	mysql.NewConversationInviteQuery,
	mysql.NewMessageQuery,
	mysql.NewEventPublisher,
	protobuf.NewEventEncoder,
)
