package middleware

import (
	"context"
	"errors"

	apiv1 "github.com/velonyapp/conversation/gen/api/v1"
	applicationcommon "github.com/velonyapp/conversation/internal/application/common"
	presentationservice "github.com/velonyapp/conversation/internal/presentation/service"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
)

type ErrorMapper middleware.Middleware

func NewErrorMapper() ErrorMapper {
	return ErrorMapper(
		func(next middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req any) (any, error) {
				reply, err := next(ctx, req)
				if err == nil {
					return reply, nil
				}

				var kratosErr *kerrors.Error
				if errors.As(err, &kratosErr) && kratosErr.Code < 500 {
					return reply, err
				}

				switch {
				// Presentation Service
				case errors.Is(err, presentationservice.ErrInvalidConversationResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidConversationBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidConversationUserResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationUserResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidConversationUserBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationUserBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidConversationAgentResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationAgentResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidConversationAgentBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationAgentBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidConversationInviteResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationInviteResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidConversationInviteFilter):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidConversationInviteFilter.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidMessageResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidMessageResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidMessageBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidMessageBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUserResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUserResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidAgentResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidAgentResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUpdateMaskPath):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUpdateMaskPath.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidPageSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidPageSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrUnauthenticated):
					return reply, kerrors.Unauthorized("",
						presentationservice.ErrUnauthenticated.Error(),
					)

				// Application Common
				case errors.Is(err, applicationcommon.ErrVersionConflict):
					return reply, kerrors.Conflict(apiv1.ErrorReason_VERSION_CONFLICT.String(),
						applicationcommon.ErrVersionConflict.Error(),
					)
				case errors.Is(err, applicationcommon.ErrForbidden):
					return reply, kerrors.Forbidden("",
						applicationcommon.ErrForbidden.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrConversationNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrUserNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrUserNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrAgentNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrAgentNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationUserNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrConversationUserNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationAgentNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrConversationAgentNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationInviteNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrConversationInviteNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrMessageNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrMessageNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidPageToken):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidPageToken.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidConversationTitle):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_CONVERSATION_TITLE_INVALID.String(),
						applicationcommon.ErrInvalidConversationTitle.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidConversationDescription):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_CONVERSATION_DESCRIPTION_INVALID.String(),
						applicationcommon.ErrInvalidConversationDescription.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationUserAlreadyExists):
					return reply, kerrors.Conflict(apiv1.ErrorReason_CONVERSATION_USER_ALREADY_EXISTS.String(),
						applicationcommon.ErrConversationUserAlreadyExists.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationAgentAlreadyExists):
					return reply, kerrors.Conflict(apiv1.ErrorReason_CONVERSATION_AGENT_ALREADY_EXISTS.String(),
						applicationcommon.ErrConversationAgentAlreadyExists.Error(),
					)
				case errors.Is(err, applicationcommon.ErrCannotActOnSelf):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrCannotActOnSelf.Error(),
					)
				case errors.Is(err, applicationcommon.ErrCannotLeaveConversation):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrCannotLeaveConversation.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationInviteCodeConflict):
					return reply, kerrors.Conflict("",
						applicationcommon.ErrConversationInviteCodeConflict.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationInviteExpired):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_CONVERSATION_INVITE_EXPIRED.String(),
						applicationcommon.ErrConversationInviteExpired.Error(),
					)
				case errors.Is(err, applicationcommon.ErrConversationInviteExhausted):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_CONVERSATION_INVITE_EXHAUSTED.String(),
						applicationcommon.ErrConversationInviteExhausted.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidConversationInviteMaxUseCount):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidConversationInviteMaxUseCount.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidConversationInviteTTL):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidConversationInviteTTL.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidMessageID):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidMessageID.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidMessageContent):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_MESSAGE_CONTENT_INVALID.String(),
						applicationcommon.ErrInvalidMessageContent.Error(),
					)

				default:
					return reply, kerrors.InternalServer("",
						"internal server error",
					).WithCause(err)
				}
			}
		},
	)
}

func (m ErrorMapper) Middleware() middleware.Middleware {
	return middleware.Middleware(m)
}
