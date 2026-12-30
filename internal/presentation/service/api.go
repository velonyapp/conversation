package service

import (
	"context"
	"errors"
	"strings"
	"time"

	v1 "github.com/velonyapp/conversation/gen/api/v1"
	"github.com/velonyapp/conversation/internal/application/command"
	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/application/query"
	expr "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	kjwt "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/resourcename"
)

var (
	ErrInvalidConversationResourceName = errors.New("invalid conversation resource name")
	ErrInvalidConversationBatchSize    = errors.New("cannot fetch more than 100 conversations at once")

	ErrInvalidConversationUserResourceName = errors.New("invalid conversation user resource name")
	ErrInvalidConversationUserBatchSize    = errors.New("cannot fetch more than 100 conversation users at once")

	ErrInvalidConversationAgentResourceName = errors.New("invalid conversation agent resource name")
	ErrInvalidConversationAgentBatchSize    = errors.New("cannot fetch more than 100 conversation agents at once")

	ErrInvalidConversationInviteResourceName = errors.New("invalid conversation invite resource name")
	ErrInvalidConversationInviteFilter       = errors.New("invalid conversation invite filter")

	ErrInvalidMessageResourceName = errors.New("invalid message resource name")
	ErrInvalidMessageBatchSize    = errors.New("cannot fetch more than 100 messages at once")

	ErrInvalidUserResourceName  = errors.New("invalid user resource name")
	ErrInvalidAgentResourceName = errors.New("invalid agent resource name")

	ErrInvalidUpdateMaskPath = errors.New("invalid update mask path")
	ErrInvalidPageSize       = errors.New("invalid page size")
	ErrUnauthenticated       = errors.New("unauthenticated")
)

const (
	conversationResourcePattern  = "conversations/{conversation}"
	conversationDefaultPageSize  = 20
	conversationMaximumPageSize  = 100
	conversationMaximumBatchSize = 100

	conversationUserResourcePattern  = "conversations/{conversation}/users/{conversation_user}"
	conversationUserDefaultPageSize  = 20
	conversationUserMaximumPageSize  = 100
	conversationUserMaximumBatchSize = 100

	conversationAgentResourcePattern  = "conversations/{conversation}/agents/{conversation_agent}"
	conversationAgentDefaultPageSize  = 20
	conversationAgentMaximumPageSize  = 100
	conversationAgentMaximumBatchSize = 100

	conversationInviteResourcePattern = "conversations/{conversation}/invites/{conversation_invite}"
	conversationInviteDefaultPageSize = 20
	conversationInviteMaximumPageSize = 100

	messageResourcePattern  = "conversations/{conversation}/messages/{message}"
	messageDefaultPageSize  = 50
	messageMaximumPageSize  = 100
	messageMaximumBatchSize = 100

	userResourcePattern  = "users/{user}"
	agentResourcePattern = "agents/{agent}"
)

type API struct {
	v1.UnimplementedConversationServiceServer

	commandBus *command.Bus
	queryBus   *query.Bus
}

func NewAPI(
	commandBus *command.Bus,
	queryBus *query.Bus,
) *API {
	return &API{
		commandBus: commandBus,
		queryBus:   queryBus,
	}
}

func (s *API) GetConversation(ctx context.Context, req *v1.GetConversationRequest) (*v1.Conversation, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetConversation{
		ActorID:        subject,
		ConversationID: conversationID,
	})
	if err != nil {
		return nil, err
	}

	c := &v1.Conversation{
		Name:        formatConversationName(result.Conversation.ID),
		Title:       result.Conversation.Title,
		Description: result.Conversation.Description,
		CreateTime:  timestamppb.New(result.Conversation.CreateTime),
		UpdateTime:  timestamppb.New(result.Conversation.UpdateTime),
	}

	return c, nil
}

func (s *API) ListConversations(ctx context.Context, req *v1.ListConversationsRequest) (*v1.ListConversationsResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	if req.PageSize < 0 {
		return nil, ErrInvalidPageSize
	}
	if req.PageSize == 0 {
		req.PageSize = conversationDefaultPageSize
	}
	req.PageSize = min(req.PageSize, conversationMaximumPageSize)

	result, err := query.Send(ctx, s.queryBus, query.ListConversations{
		ActorID:   subject,
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
	})
	if err != nil {
		return nil, err
	}

	conversations := make([]*v1.Conversation, len(result.Conversations))
	for i, conversation := range result.Conversations {
		conversations[i] = &v1.Conversation{
			Name:        formatConversationName(conversation.ID),
			Title:       conversation.Title,
			Description: conversation.Description,
			CreateTime:  timestamppb.New(conversation.CreateTime),
			UpdateTime:  timestamppb.New(conversation.UpdateTime),
		}
	}

	return &v1.ListConversationsResponse{
		Conversations: conversations,
		NextPageToken: result.NextPageToken,
	}, nil
}

func (s *API) BatchGetConversations(ctx context.Context, req *v1.BatchGetConversationsRequest) (*v1.BatchGetConversationsResponse, error) {
	if len(req.Names) > conversationMaximumBatchSize {
		return nil, ErrInvalidConversationBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		conversationID, err := parseConversationName(name)
		if err != nil {
			return nil, err
		}

		conversationIDs[i] = conversationID
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetConversations{
		ActorID:         subject,
		ConversationIDs: conversationIDs,
	})
	if err != nil {
		return nil, err
	}

	conversations := make([]*v1.Conversation, len(result.Conversations))
	for i, conversation := range result.Conversations {
		conversations[i] = &v1.Conversation{
			Name:        formatConversationName(conversation.ID),
			Title:       conversation.Title,
			Description: conversation.Description,
			CreateTime:  timestamppb.New(conversation.CreateTime),
			UpdateTime:  timestamppb.New(conversation.UpdateTime),
		}
	}

	return &v1.BatchGetConversationsResponse{
		Conversations: conversations,
	}, nil
}

func (s *API) LookupConversations(ctx context.Context, req *v1.LookupConversationsRequest) (*v1.LookupConversationsResponse, error) {
	if len(req.Names) > conversationMaximumBatchSize {
		return nil, ErrInvalidConversationBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		conversationID, err := parseConversationName(name)
		if err != nil {
			return nil, err
		}

		conversationIDs[i] = conversationID
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupConversations{
		ActorID:         subject,
		ConversationIDs: conversationIDs,
	})
	if err != nil {
		return nil, err
	}

	conversations := make(map[string]*v1.Conversation, len(result.Conversations))
	for i, name := range req.Names {
		conversation, ok := result.Conversations[conversationIDs[i]]
		if !ok {
			continue
		}

		conversations[name] = &v1.Conversation{
			Name:        formatConversationName(conversation.ID),
			Title:       conversation.Title,
			Description: conversation.Description,
			CreateTime:  timestamppb.New(conversation.CreateTime),
			UpdateTime:  timestamppb.New(conversation.UpdateTime),
		}
	}

	return &v1.LookupConversationsResponse{
		Conversations: conversations,
	}, nil
}

func (s *API) CreateConversation(ctx context.Context, req *v1.CreateConversationRequest) (*v1.Conversation, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.CreateConversation{
		ActorID:     subject,
		Title:       req.Conversation.Title,
		Description: req.Conversation.Description,
	})
	if err != nil {
		return nil, err
	}

	return &v1.Conversation{
		Name:        formatConversationName(result.Conversation.ID),
		Title:       result.Conversation.Title,
		Description: result.Conversation.Description,
		CreateTime:  timestamppb.New(result.Conversation.CreateTime),
		UpdateTime:  timestamppb.New(result.Conversation.UpdateTime),
	}, nil
}

func (s *API) UpdateConversation(ctx context.Context, req *v1.UpdateConversationRequest) (*v1.Conversation, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Conversation.Name)
	if err != nil {
		return nil, err
	}

	var title, description *string
	if req.UpdateMask == nil || len(req.UpdateMask.Paths) == 0 {
		if req.Conversation.Title != "" {
			value := req.Conversation.Title
			title = &value
		}
		if req.Conversation.Description != "" {
			value := req.Conversation.Description
			description = &value
		}
	} else {
		for _, path := range req.UpdateMask.Paths {
			switch path {
			case "*":
				if len(req.UpdateMask.Paths) > 1 {
					return nil, ErrInvalidUpdateMaskPath
				}

				titleValue := req.Conversation.Title
				title = &titleValue

				descriptionValue := req.Conversation.Description
				description = &descriptionValue

			case "title":
				value := req.Conversation.Title
				title = &value

			case "description":
				value := req.Conversation.Description
				description = &value

			default:
				return nil, ErrInvalidUpdateMaskPath
			}
		}
	}

	result, err := command.Send(ctx, s.commandBus, command.UpdateConversation{
		ActorID:        subject,
		ConversationID: conversationID,
		Title:          title,
		Description:    description,
	})
	if err != nil {
		return nil, err
	}

	c := &v1.Conversation{
		Name:        formatConversationName(result.Conversation.ID),
		Title:       result.Conversation.Title,
		Description: result.Conversation.Description,
		CreateTime:  timestamppb.New(result.Conversation.CreateTime),
		UpdateTime:  timestamppb.New(result.Conversation.UpdateTime),
	}

	return c, nil
}

func (s *API) DeleteConversation(ctx context.Context, req *v1.DeleteConversationRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.DeleteConversation{
		ActorID:        subject,
		ConversationID: conversationID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *API) PreviewConversation(ctx context.Context, req *v1.PreviewConversationRequest) (*v1.PreviewConversationResponse, error) {
	conversationID, err := parseConversationName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.PreviewConversation{
		ConversationID: conversationID,
		Code:           req.Code,
	})
	if err != nil {
		return nil, err
	}

	return &v1.PreviewConversationResponse{
		Title:       result.Preview.Title,
		Description: result.Preview.Description,
		UserCount:   result.Preview.UserCount,
	}, nil
}

func (s *API) JoinConversation(ctx context.Context, req *v1.JoinConversationRequest) (*v1.Conversation, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.JoinConversation{
		ActorID:        subject,
		ConversationID: conversationID,
		Code:           req.Code,
	})
	if err != nil {
		return nil, err
	}

	c := &v1.Conversation{
		Name:        formatConversationName(result.Conversation.ID),
		Title:       result.Conversation.Title,
		Description: result.Conversation.Description,
		CreateTime:  timestamppb.New(result.Conversation.CreateTime),
		UpdateTime:  timestamppb.New(result.Conversation.UpdateTime),
	}

	return c, nil
}

func (s *API) LeaveConversation(ctx context.Context, req *v1.LeaveConversationRequest) (*v1.LeaveConversationResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.LeaveConversation{
		ActorID:        subject,
		ConversationID: conversationID,
	}); err != nil {
		return nil, err
	}

	return &v1.LeaveConversationResponse{}, nil
}

func (s *API) GetConversationUser(ctx context.Context, req *v1.GetConversationUserRequest) (*v1.ConversationUser, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationUserID, err := parseConversationUserName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetConversationUser{
		ActorID:            subject,
		ConversationID:     conversationID,
		ConversationUserID: conversationUserID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ConversationUser{
		Name:       formatConversationUserName(conversationID, result.ConversationUser.ID),
		User:       formatUserName(result.ConversationUser.UserID),
		Role:       formatConversationUserRoleAPIV1(result.ConversationUser.Role),
		CreateTime: timestamppb.New(result.ConversationUser.CreateTime),
		UpdateTime: timestamppb.New(result.ConversationUser.UpdateTime),
	}, nil
}

func (s *API) ListConversationUsers(ctx context.Context, req *v1.ListConversationUsersRequest) (*v1.ListConversationUsersResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}

	if req.PageSize < 0 {
		return nil, ErrInvalidPageSize
	}
	if req.PageSize == 0 {
		req.PageSize = conversationUserDefaultPageSize
	}
	req.PageSize = min(req.PageSize, conversationUserMaximumPageSize)

	result, err := query.Send(ctx, s.queryBus, query.ListConversationUsers{
		ActorID:        subject,
		ConversationID: conversationID,
		PageSize:       req.PageSize,
		PageToken:      req.PageToken,
	})
	if err != nil {
		return nil, err
	}

	conversationUsers := make([]*v1.ConversationUser, len(result.ConversationUsers))
	for i, conversationUser := range result.ConversationUsers {
		conversationUsers[i] = &v1.ConversationUser{
			Name:       formatConversationUserName(conversationID, conversationUser.ID),
			User:       formatUserName(conversationUser.UserID),
			Role:       formatConversationUserRoleAPIV1(conversationUser.Role),
			CreateTime: timestamppb.New(conversationUser.CreateTime),
			UpdateTime: timestamppb.New(conversationUser.UpdateTime),
		}
	}

	return &v1.ListConversationUsersResponse{
		ConversationUsers: conversationUsers,
		NextPageToken:     result.NextPageToken,
	}, nil
}

func (s *API) BatchGetConversationUsers(ctx context.Context, req *v1.BatchGetConversationUsersRequest) (*v1.BatchGetConversationUsersResponse, error) {
	if len(req.Names) > conversationUserMaximumBatchSize {
		return nil, ErrInvalidConversationUserBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	conversationUserIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameConversationID, conversationUserID, err := parseConversationUserName(name)
		if err != nil {
			return nil, err
		}
		if nameConversationID != conversationID {
			return nil, ErrInvalidConversationUserResourceName
		}

		conversationUserIDs[i] = conversationUserID
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetConversationUsers{
		ActorID:             subject,
		ConversationID:      conversationID,
		ConversationUserIDs: conversationUserIDs,
	})
	if err != nil {
		return nil, err
	}

	conversationUsers := make([]*v1.ConversationUser, len(result.ConversationUsers))
	for i, conversationUser := range result.ConversationUsers {
		conversationUsers[i] = &v1.ConversationUser{
			Name:       formatConversationUserName(conversationID, conversationUser.ID),
			User:       formatUserName(conversationUser.UserID),
			Role:       formatConversationUserRoleAPIV1(conversationUser.Role),
			CreateTime: timestamppb.New(conversationUser.CreateTime),
			UpdateTime: timestamppb.New(conversationUser.UpdateTime),
		}
	}

	return &v1.BatchGetConversationUsersResponse{
		ConversationUsers: conversationUsers,
	}, nil
}

func (s *API) LookupConversationUsers(ctx context.Context, req *v1.LookupConversationUsersRequest) (*v1.LookupConversationUsersResponse, error) {
	if len(req.Names)+len(req.Users) > conversationUserMaximumBatchSize {
		return nil, ErrInvalidConversationUserBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	conversationUserIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameConversationID, conversationUserID, err := parseConversationUserName(name)
		if err != nil {
			return nil, err
		}
		if nameConversationID != conversationID {
			return nil, ErrInvalidConversationUserResourceName
		}

		conversationUserIDs[i] = conversationUserID
	}
	userIDs := make([]string, len(req.Users))
	for i, user := range req.Users {
		userID, err := parseUserName(user)
		if err != nil {
			return nil, err
		}

		userIDs[i] = userID
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupConversationUsers{
		ActorID:             subject,
		ConversationID:      conversationID,
		ConversationUserIDs: conversationUserIDs,
		UserIDs:             userIDs,
	})
	if err != nil {
		return nil, err
	}

	conversationUsers := make(map[string]*v1.ConversationUser, len(result.ConversationUsers)+len(result.ConversationUsersByUser))
	for i, name := range req.Names {
		conversationUser, ok := result.ConversationUsers[conversationUserIDs[i]]
		if !ok {
			continue
		}

		conversationUsers[name] = &v1.ConversationUser{
			Name:       formatConversationUserName(conversationID, conversationUser.ID),
			User:       formatUserName(conversationUser.UserID),
			Role:       formatConversationUserRoleAPIV1(conversationUser.Role),
			CreateTime: timestamppb.New(conversationUser.CreateTime),
			UpdateTime: timestamppb.New(conversationUser.UpdateTime),
		}
	}
	for i, user := range req.Users {
		conversationUser, ok := result.ConversationUsersByUser[userIDs[i]]
		if !ok {
			continue
		}

		conversationUsers[user] = &v1.ConversationUser{
			Name:       formatConversationUserName(conversationID, conversationUser.ID),
			User:       formatUserName(conversationUser.UserID),
			Role:       formatConversationUserRoleAPIV1(conversationUser.Role),
			CreateTime: timestamppb.New(conversationUser.CreateTime),
			UpdateTime: timestamppb.New(conversationUser.UpdateTime),
		}
	}

	return &v1.LookupConversationUsersResponse{
		ConversationUsers: conversationUsers,
	}, nil
}

func (s *API) DeleteConversationUser(ctx context.Context, req *v1.DeleteConversationUserRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationUserID, err := parseConversationUserName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.KickConversationUser{
		ActorID:        subject,
		ConversationID: conversationID,
		TargetID:       conversationUserID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *API) CreateConversationUser(ctx context.Context, req *v1.CreateConversationUserRequest) (*v1.ConversationUser, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	userID, err := parseUserName(req.ConversationUser.User)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.AddConversationUser{
		ActorID:        subject,
		ConversationID: conversationID,
		UserID:         userID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ConversationUser{
		Name:       formatConversationUserName(conversationID, result.ConversationUser.ID),
		User:       formatUserName(result.ConversationUser.UserID),
		Role:       formatConversationUserRoleAPIV1(result.ConversationUser.Role),
		CreateTime: timestamppb.New(result.ConversationUser.CreateTime),
		UpdateTime: timestamppb.New(result.ConversationUser.UpdateTime),
	}, nil
}

func (s *API) ElectConversationUser(ctx context.Context, req *v1.ElectConversationUserRequest) (*v1.ConversationUser, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationUserID, err := parseConversationUserName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.ElectConversationUser{
		ActorID:        subject,
		ConversationID: conversationID,
		TargetID:       conversationUserID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ConversationUser{
		Name:       formatConversationUserName(conversationID, result.ConversationUser.ID),
		User:       formatUserName(result.ConversationUser.UserID),
		Role:       formatConversationUserRoleAPIV1(result.ConversationUser.Role),
		CreateTime: timestamppb.New(result.ConversationUser.CreateTime),
		UpdateTime: timestamppb.New(result.ConversationUser.UpdateTime),
	}, nil
}

func (s *API) PromoteConversationUser(ctx context.Context, req *v1.PromoteConversationUserRequest) (*v1.ConversationUser, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationUserID, err := parseConversationUserName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.PromoteConversationUser{
		ActorID:        subject,
		ConversationID: conversationID,
		TargetID:       conversationUserID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ConversationUser{
		Name:       formatConversationUserName(conversationID, result.ConversationUser.ID),
		User:       formatUserName(result.ConversationUser.UserID),
		Role:       formatConversationUserRoleAPIV1(result.ConversationUser.Role),
		CreateTime: timestamppb.New(result.ConversationUser.CreateTime),
		UpdateTime: timestamppb.New(result.ConversationUser.UpdateTime),
	}, nil
}

func (s *API) DemoteConversationUser(ctx context.Context, req *v1.DemoteConversationUserRequest) (*v1.ConversationUser, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationUserID, err := parseConversationUserName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.DemoteConversationUser{
		ActorID:        subject,
		ConversationID: conversationID,
		TargetID:       conversationUserID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ConversationUser{
		Name:       formatConversationUserName(conversationID, result.ConversationUser.ID),
		User:       formatUserName(result.ConversationUser.UserID),
		Role:       formatConversationUserRoleAPIV1(result.ConversationUser.Role),
		CreateTime: timestamppb.New(result.ConversationUser.CreateTime),
		UpdateTime: timestamppb.New(result.ConversationUser.UpdateTime),
	}, nil
}

func (s *API) GetConversationAgent(ctx context.Context, req *v1.GetConversationAgentRequest) (*v1.ConversationAgent, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationAgentID, err := parseConversationAgentName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetConversationAgent{
		ActorID:             subject,
		ConversationID:      conversationID,
		ConversationAgentID: conversationAgentID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ConversationAgent{
		Name:       formatConversationAgentName(conversationID, result.ConversationAgent.ID),
		Agent:      formatAgentName(result.ConversationAgent.AgentID),
		CreateTime: timestamppb.New(result.ConversationAgent.CreateTime),
	}, nil
}

func (s *API) ListConversationAgents(ctx context.Context, req *v1.ListConversationAgentsRequest) (*v1.ListConversationAgentsResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}

	if req.PageSize < 0 {
		return nil, ErrInvalidPageSize
	}
	if req.PageSize == 0 {
		req.PageSize = conversationAgentDefaultPageSize
	}
	req.PageSize = min(req.PageSize, conversationAgentMaximumPageSize)

	result, err := query.Send(ctx, s.queryBus, query.ListConversationAgents{
		ActorID:        subject,
		ConversationID: conversationID,
		PageSize:       req.PageSize,
		PageToken:      req.PageToken,
	})
	if err != nil {
		return nil, err
	}

	conversationAgents := make([]*v1.ConversationAgent, len(result.ConversationAgents))
	for i, conversationAgent := range result.ConversationAgents {
		conversationAgents[i] = &v1.ConversationAgent{
			Name:       formatConversationAgentName(conversationID, conversationAgent.ID),
			Agent:      formatAgentName(conversationAgent.AgentID),
			CreateTime: timestamppb.New(conversationAgent.CreateTime),
		}
	}

	return &v1.ListConversationAgentsResponse{
		ConversationAgents: conversationAgents,
		NextPageToken:      result.NextPageToken,
	}, nil
}

func (s *API) BatchGetConversationAgents(ctx context.Context, req *v1.BatchGetConversationAgentsRequest) (*v1.BatchGetConversationAgentsResponse, error) {
	if len(req.Names) > conversationAgentMaximumBatchSize {
		return nil, ErrInvalidConversationAgentBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	conversationAgentIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameConversationID, conversationAgentID, err := parseConversationAgentName(name)
		if err != nil {
			return nil, err
		}
		if nameConversationID != conversationID {
			return nil, ErrInvalidConversationAgentResourceName
		}

		conversationAgentIDs[i] = conversationAgentID
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetConversationAgents{
		ActorID:              subject,
		ConversationID:       conversationID,
		ConversationAgentIDs: conversationAgentIDs,
	})
	if err != nil {
		return nil, err
	}

	conversationAgents := make([]*v1.ConversationAgent, len(result.ConversationAgents))
	for i, conversationAgent := range result.ConversationAgents {
		conversationAgents[i] = &v1.ConversationAgent{
			Name:       formatConversationAgentName(conversationID, conversationAgent.ID),
			Agent:      formatAgentName(conversationAgent.AgentID),
			CreateTime: timestamppb.New(conversationAgent.CreateTime),
		}
	}

	return &v1.BatchGetConversationAgentsResponse{
		ConversationAgents: conversationAgents,
	}, nil
}

func (s *API) LookupConversationAgents(ctx context.Context, req *v1.LookupConversationAgentsRequest) (*v1.LookupConversationAgentsResponse, error) {
	if len(req.Names)+len(req.Agents) > conversationAgentMaximumBatchSize {
		return nil, ErrInvalidConversationAgentBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	conversationAgentIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameConversationID, conversationAgentID, err := parseConversationAgentName(name)
		if err != nil {
			return nil, err
		}
		if nameConversationID != conversationID {
			return nil, ErrInvalidConversationAgentResourceName
		}

		conversationAgentIDs[i] = conversationAgentID
	}
	agentIDs := make([]string, len(req.Agents))
	for i, agent := range req.Agents {
		agentID, err := parseAgentName(agent)
		if err != nil {
			return nil, err
		}

		agentIDs[i] = agentID
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupConversationAgents{
		ActorID:              subject,
		ConversationID:       conversationID,
		ConversationAgentIDs: conversationAgentIDs,
		AgentIDs:             agentIDs,
	})
	if err != nil {
		return nil, err
	}

	conversationAgents := make(map[string]*v1.ConversationAgent, len(result.ConversationAgents)+len(result.ConversationAgentsByAgent))
	for i, name := range req.Names {
		conversationAgent, ok := result.ConversationAgents[conversationAgentIDs[i]]
		if !ok {
			continue
		}

		conversationAgents[name] = &v1.ConversationAgent{
			Name:       formatConversationAgentName(conversationID, conversationAgent.ID),
			Agent:      formatAgentName(conversationAgent.AgentID),
			CreateTime: timestamppb.New(conversationAgent.CreateTime),
		}
	}
	for i, agent := range req.Agents {
		conversationAgent, ok := result.ConversationAgentsByAgent[agentIDs[i]]
		if !ok {
			continue
		}

		conversationAgents[agent] = &v1.ConversationAgent{
			Name:       formatConversationAgentName(conversationID, conversationAgent.ID),
			Agent:      formatAgentName(conversationAgent.AgentID),
			CreateTime: timestamppb.New(conversationAgent.CreateTime),
		}
	}

	return &v1.LookupConversationAgentsResponse{
		ConversationAgents: conversationAgents,
	}, nil
}

func (s *API) CreateConversationAgent(ctx context.Context, req *v1.CreateConversationAgentRequest) (*v1.ConversationAgent, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	agentID, err := parseAgentName(req.ConversationAgent.Agent)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.AddConversationAgent{
		ActorID:        subject,
		ConversationID: conversationID,
		AgentID:        agentID,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ConversationAgent{
		Name:       formatConversationAgentName(conversationID, result.ConversationAgent.ID),
		Agent:      formatAgentName(result.ConversationAgent.AgentID),
		CreateTime: timestamppb.New(result.ConversationAgent.CreateTime),
	}, nil
}

func (s *API) DeleteConversationAgent(ctx context.Context, req *v1.DeleteConversationAgentRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationAgentID, err := parseConversationAgentName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.RemoveConversationAgent{
		ActorID:        subject,
		ConversationID: conversationID,
		TargetID:       conversationAgentID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *API) ListConversationInvites(ctx context.Context, req *v1.ListConversationInvitesRequest) (*v1.ListConversationInvitesResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}

	active, err := parseConversationInviteFilter(req.Filter)
	if err != nil {
		return nil, err
	}

	if req.PageSize < 0 {
		return nil, ErrInvalidPageSize
	}
	if req.PageSize == 0 {
		req.PageSize = conversationInviteDefaultPageSize
	}
	req.PageSize = min(req.PageSize, conversationInviteMaximumPageSize)

	result, err := query.Send(ctx, s.queryBus, query.ListConversationInvites{
		ActorID:        subject,
		ConversationID: conversationID,
		Active:         active,
		PageSize:       req.PageSize,
		PageToken:      req.PageToken,
	})
	if err != nil {
		return nil, err
	}

	invites := make([]*v1.ConversationInvite, len(result.ConversationInvites))
	for i, invite := range result.ConversationInvites {
		invites[i] = formatConversationInviteAPIV1(invite)
	}

	return &v1.ListConversationInvitesResponse{
		ConversationInvites: invites,
		NextPageToken:       result.NextPageToken,
	}, nil
}

func (s *API) CreateConversationInvite(ctx context.Context, req *v1.CreateConversationInviteRequest) (*v1.ConversationInvite, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}

	var (
		maxUseCount *int32
		ttl         *time.Duration
	)
	if req.ConversationInvite != nil {
		if req.ConversationInvite.MaxUseCount != nil {
			value := *req.ConversationInvite.MaxUseCount
			maxUseCount = &value
		}
		if req.ConversationInvite.Ttl != nil {
			value := req.ConversationInvite.Ttl.AsDuration()
			ttl = &value
		}
	}

	result, err := command.Send(ctx, s.commandBus, command.CreateConversationInvite{
		ActorID:        subject,
		ConversationID: conversationID,
		MaxUseCount:    maxUseCount,
		TTL:            ttl,
	})
	if err != nil {
		return nil, err
	}

	return formatConversationInviteAPIV1(result.ConversationInvite), nil
}

func (s *API) DeleteConversationInvite(ctx context.Context, req *v1.DeleteConversationInviteRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, conversationInviteID, err := parseConversationInviteName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.DeleteConversationInvite{
		ActorID:              subject,
		ConversationID:       conversationID,
		ConversationInviteID: conversationInviteID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *API) GetMessage(ctx context.Context, req *v1.GetMessageRequest) (*v1.Message, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, messageID, err := parseMessageName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetMessage{
		ActorID:        subject,
		ConversationID: conversationID,
		MessageID:      messageID,
	})
	if err != nil {
		return nil, err
	}

	m := &v1.Message{
		Name:       formatMessageName(result.Message.ConversationID, result.Message.ID),
		Content:    result.Message.Content,
		CreateTime: timestamppb.New(result.Message.CreateTime),
		UpdateTime: timestamppb.New(result.Message.UpdateTime),
	}
	if userID := result.Message.UserID; userID != nil {
		value := formatUserName(*userID)
		m.User = &value
	}

	return m, nil
}

func (s *API) ListMessages(ctx context.Context, req *v1.ListMessagesRequest) (*v1.ListMessagesResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}

	if req.PageSize < 0 {
		return nil, ErrInvalidPageSize
	}
	if req.PageSize == 0 {
		req.PageSize = messageDefaultPageSize
	}
	req.PageSize = min(req.PageSize, messageMaximumPageSize)

	result, err := query.Send(ctx, s.queryBus, query.ListMessages{
		ActorID:        subject,
		ConversationID: conversationID,
		PageSize:       req.PageSize,
		PageToken:      req.PageToken,
	})
	if err != nil {
		return nil, err
	}

	messages := make([]*v1.Message, len(result.Messages))
	for i, message := range result.Messages {
		messages[i] = &v1.Message{
			Name:       formatMessageName(conversationID, message.ID),
			Content:    message.Content,
			CreateTime: timestamppb.New(message.CreateTime),
			UpdateTime: timestamppb.New(message.UpdateTime),
		}
		if userID := message.UserID; userID != nil {
			value := formatUserName(*userID)
			messages[i].User = &value
		}
	}

	return &v1.ListMessagesResponse{
		Messages:      messages,
		NextPageToken: result.NextPageToken,
	}, nil
}

func (s *API) BatchGetMessages(ctx context.Context, req *v1.BatchGetMessagesRequest) (*v1.BatchGetMessagesResponse, error) {
	if len(req.Names) > messageMaximumBatchSize {
		return nil, ErrInvalidMessageBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	messageNames := make([]query.BatchGetMessage, len(req.Names))
	for i, name := range req.Names {
		nameConversationID, messageID, err := parseMessageName(name)
		if err != nil {
			return nil, err
		}
		if nameConversationID == "-" || (conversationID != "-" && nameConversationID != conversationID) {
			return nil, ErrInvalidMessageResourceName
		}

		messageNames[i] = query.BatchGetMessage{
			ConversationID: nameConversationID,
			MessageID:      messageID,
		}
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetMessages{
		ActorID:        subject,
		ConversationID: conversationID,
		Messages:       messageNames,
	})
	if err != nil {
		return nil, err
	}

	messages := make([]*v1.Message, len(result.Messages))
	for i, message := range result.Messages {
		if message.ConversationID != messageNames[i].ConversationID {
			return nil, common.ErrMessageNotFound
		}

		messages[i] = &v1.Message{
			Name:       formatMessageName(message.ConversationID, message.ID),
			Content:    message.Content,
			CreateTime: timestamppb.New(message.CreateTime),
			UpdateTime: timestamppb.New(message.UpdateTime),
		}
		if userID := message.UserID; userID != nil {
			value := formatUserName(*userID)
			messages[i].User = &value
		}
	}

	return &v1.BatchGetMessagesResponse{
		Messages: messages,
	}, nil
}

func (s *API) LookupMessages(ctx context.Context, req *v1.LookupMessagesRequest) (*v1.LookupMessagesResponse, error) {
	if len(req.Names) > messageMaximumBatchSize {
		return nil, ErrInvalidMessageBatchSize
	}

	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}
	messageNames := make([]query.LookupMessage, len(req.Names))
	for i, name := range req.Names {
		nameConversationID, messageID, err := parseMessageName(name)
		if err != nil {
			return nil, err
		}
		if nameConversationID == "-" || (conversationID != "-" && nameConversationID != conversationID) {
			return nil, ErrInvalidMessageResourceName
		}

		messageNames[i] = query.LookupMessage{
			ConversationID: nameConversationID,
			MessageID:      messageID,
		}
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupMessages{
		ActorID:        subject,
		ConversationID: conversationID,
		Messages:       messageNames,
	})
	if err != nil {
		return nil, err
	}

	messages := make(map[string]*v1.Message, len(result.Messages))
	for i, name := range req.Names {
		message, ok := result.Messages[messageNames[i]]
		if !ok || message.ConversationID != messageNames[i].ConversationID {
			continue
		}

		messages[name] = &v1.Message{
			Name:       formatMessageName(message.ConversationID, message.ID),
			Content:    message.Content,
			CreateTime: timestamppb.New(message.CreateTime),
			UpdateTime: timestamppb.New(message.UpdateTime),
		}
		if userID := message.UserID; userID != nil {
			value := formatUserName(*userID)
			messages[name].User = &value
		}
	}

	return &v1.LookupMessagesResponse{
		Messages: messages,
	}, nil
}

func (s *API) CreateMessage(ctx context.Context, req *v1.CreateMessageRequest) (*v1.Message, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, err := parseConversationName(req.Parent)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.CreateMessage{
		ActorID:        subject,
		ConversationID: conversationID,
		MessageID:      req.MessageId,
		Content:        req.Message.Content,
	})
	if err != nil {
		return nil, err
	}

	m := &v1.Message{
		Name:       formatMessageName(conversationID, result.Message.ID),
		Content:    result.Message.Content,
		CreateTime: timestamppb.New(result.Message.CreateTime),
		UpdateTime: timestamppb.New(result.Message.UpdateTime),
	}
	if userID := result.Message.UserID; userID != nil {
		value := formatUserName(*userID)
		m.User = &value
	}

	return m, nil
}

func (s *API) UpdateMessage(ctx context.Context, req *v1.UpdateMessageRequest) (*v1.Message, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, messageID, err := parseMessageName(req.Message.Name)
	if err != nil {
		return nil, err
	}

	var content *string
	if req.UpdateMask == nil || len(req.UpdateMask.Paths) == 0 {
		if req.Message.Content != "" {
			value := req.Message.Content
			content = &value
		}
	} else {
		for _, path := range req.UpdateMask.Paths {
			switch path {
			case "*":
				if len(req.UpdateMask.Paths) > 1 {
					return nil, ErrInvalidUpdateMaskPath
				}

				value := req.Message.Content
				content = &value

			case "content":
				value := req.Message.Content
				content = &value

			default:
				return nil, ErrInvalidUpdateMaskPath
			}
		}
	}

	if content == nil {
		result, err := query.Send(ctx, s.queryBus, query.GetMessage{
			ActorID:        subject,
			ConversationID: conversationID,
			MessageID:      messageID,
		})
		if err != nil {
			return nil, err
		}

		m := &v1.Message{
			Name:       formatMessageName(conversationID, result.Message.ID),
			Content:    result.Message.Content,
			CreateTime: timestamppb.New(result.Message.CreateTime),
			UpdateTime: timestamppb.New(result.Message.UpdateTime),
		}
		if userID := result.Message.UserID; userID != nil {
			value := formatUserName(*userID)
			m.User = &value
		}

		return m, nil
	}

	result, err := command.Send(ctx, s.commandBus, command.EditMessage{
		ActorID:        subject,
		ConversationID: conversationID,
		MessageID:      messageID,
		Content:        *content,
	})
	if err != nil {
		return nil, err
	}

	m := &v1.Message{
		Name:       formatMessageName(conversationID, result.Message.ID),
		Content:    result.Message.Content,
		CreateTime: timestamppb.New(result.Message.CreateTime),
		UpdateTime: timestamppb.New(result.Message.UpdateTime),
	}
	if userID := result.Message.UserID; userID != nil {
		value := formatUserName(*userID)
		m.User = &value
	}

	return m, nil
}

func (s *API) DeleteMessage(ctx context.Context, req *v1.DeleteMessageRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	conversationID, messageID, err := parseMessageName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.DeleteMessage{
		ActorID:        subject,
		ConversationID: conversationID,
		MessageID:      messageID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func formatConversationInviteAPIV1(invite common.ConversationInviteResult) *v1.ConversationInvite {
	ci := &v1.ConversationInvite{
		Name:        formatConversationInviteName(invite.ConversationID, invite.ID),
		Code:        invite.Code,
		UseCount:    invite.UseCount,
		MaxUseCount: invite.MaxUseCount,
		Active:      invite.Active,
		CreateTime:  timestamppb.New(invite.CreateTime),
		UpdateTime:  timestamppb.New(invite.UpdateTime),
	}
	if userID := invite.UserID; userID != nil {
		value := formatUserName(*userID)
		ci.User = &value
	}
	if expireTime := invite.ExpireTime; expireTime != nil {
		ci.ExpireTime = timestamppb.New(*expireTime)
	}

	return ci
}

var conversationInviteFilterDeclarations = func() *filtering.Declarations {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("active", filtering.TypeBool),
		filtering.DeclareIdent("true", filtering.TypeBool),
		filtering.DeclareIdent("false", filtering.TypeBool),
	)
	if err != nil {
		panic(err)
	}

	return declarations
}()

func parseConversationInviteFilter(raw string) (*bool, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	parsed, err := filtering.ParseFilterString(raw, conversationInviteFilterDeclarations)
	if err != nil {
		return nil, ErrInvalidConversationInviteFilter
	}
	if parsed.CheckedExpr == nil || parsed.CheckedExpr.Expr == nil {
		return nil, nil
	}

	return extractConversationInviteActiveFilter(parsed.CheckedExpr.Expr)
}

func extractConversationInviteActiveFilter(e *expr.Expr) (*bool, error) {
	switch kind := e.ExprKind.(type) {
	case *expr.Expr_IdentExpr:
		if kind.IdentExpr.Name == "active" {
			value := true
			return &value, nil
		}
		return nil, ErrInvalidConversationInviteFilter

	case *expr.Expr_CallExpr:
		call := kind.CallExpr
		switch call.Function {
		case filtering.FunctionNot:
			if len(call.Args) != 1 {
				return nil, ErrInvalidConversationInviteFilter
			}
			inner, err := extractConversationInviteActiveFilter(call.Args[0])
			if err != nil || inner == nil {
				return nil, ErrInvalidConversationInviteFilter
			}
			value := !*inner
			return &value, nil

		case filtering.FunctionEquals, filtering.FunctionNotEquals:
			if len(call.Args) != 2 {
				return nil, ErrInvalidConversationInviteFilter
			}
			boolValue, ok := extractActiveBoolComparison(call.Args[0], call.Args[1])
			if !ok {
				return nil, ErrInvalidConversationInviteFilter
			}
			if call.Function == filtering.FunctionNotEquals {
				boolValue = !boolValue
			}
			return &boolValue, nil

		default:
			return nil, ErrInvalidConversationInviteFilter
		}

	default:
		return nil, ErrInvalidConversationInviteFilter
	}
}

func extractActiveBoolComparison(lhs, rhs *expr.Expr) (bool, bool) {
	ident := lhs.GetIdentExpr()
	if ident == nil || ident.Name != "active" {
		return false, false
	}

	return extractBoolLiteral(rhs)
}

func extractBoolLiteral(e *expr.Expr) (bool, bool) {
	if c := e.GetConstExpr(); c != nil {
		if b, ok := c.ConstantKind.(*expr.Constant_BoolValue); ok {
			return b.BoolValue, true
		}
	}
	if ident := e.GetIdentExpr(); ident != nil {
		switch ident.Name {
		case "true":
			return true, true
		case "false":
			return false, true
		}
	}

	return false, false
}

func formatConversationUserRoleAPIV1(format string) v1.ConversationUser_Role {
	switch format {
	case "OWNER":
		return v1.ConversationUser_OWNER
	case "ADMIN":
		return v1.ConversationUser_ADMIN
	case "MEMBER":
		return v1.ConversationUser_MEMBER
	default:
		return v1.ConversationUser_ROLE_UNSPECIFIED
	}
}

func parseSubject(ctx context.Context) (string, error) {
	claims, ok := kjwt.FromContext(ctx)
	if !ok {
		return "", ErrUnauthenticated
	}

	subject, err := claims.GetSubject()
	if err != nil || subject == "" {
		return "", ErrUnauthenticated
	}

	return subject, nil
}

func parseConversationName(name string) (string, error) {
	var conversationID string
	if err := resourcename.Sscan(name, conversationResourcePattern, &conversationID); err != nil {
		return "", ErrInvalidConversationResourceName
	}

	return conversationID, nil
}

func formatConversationName(conversationID string) string {
	return resourcename.Sprint(conversationResourcePattern, conversationID)
}

func parseUserName(name string) (string, error) {
	var userID string
	if err := resourcename.Sscan(name, userResourcePattern, &userID); err != nil {
		return "", ErrInvalidUserResourceName
	}

	return userID, nil
}

func formatUserName(userID string) string {
	return resourcename.Sprint(userResourcePattern, userID)
}

func parseAgentName(name string) (string, error) {
	var agentID string
	if err := resourcename.Sscan(name, agentResourcePattern, &agentID); err != nil {
		return "", ErrInvalidAgentResourceName
	}

	return agentID, nil
}

func formatAgentName(agentID string) string {
	return resourcename.Sprint(agentResourcePattern, agentID)
}

func parseConversationUserName(name string) (string, string, error) {
	var conversationID, conversationUserID string
	if err := resourcename.Sscan(name, conversationUserResourcePattern, &conversationID, &conversationUserID); err != nil {
		return "", "", ErrInvalidConversationUserResourceName
	}

	return conversationID, conversationUserID, nil
}

func formatConversationUserName(conversationID string, conversationUserID string) string {
	return resourcename.Sprint(conversationUserResourcePattern, conversationID, conversationUserID)
}

func parseConversationAgentName(name string) (string, string, error) {
	var conversationID, conversationAgentID string
	if err := resourcename.Sscan(name, conversationAgentResourcePattern, &conversationID, &conversationAgentID); err != nil {
		return "", "", ErrInvalidConversationAgentResourceName
	}

	return conversationID, conversationAgentID, nil
}

func formatConversationAgentName(conversationID string, conversationAgentID string) string {
	return resourcename.Sprint(conversationAgentResourcePattern, conversationID, conversationAgentID)
}

func parseConversationInviteName(name string) (string, string, error) {
	var conversationID, conversationInviteID string
	if err := resourcename.Sscan(name, conversationInviteResourcePattern, &conversationID, &conversationInviteID); err != nil {
		return "", "", ErrInvalidConversationInviteResourceName
	}

	return conversationID, conversationInviteID, nil
}

func formatConversationInviteName(conversationID string, conversationInviteID string) string {
	return resourcename.Sprint(conversationInviteResourcePattern, conversationID, conversationInviteID)
}

func parseMessageName(name string) (string, string, error) {
	var conversationID, messageID string
	if err := resourcename.Sscan(name, messageResourcePattern, &conversationID, &messageID); err != nil {
		return "", "", ErrInvalidMessageResourceName
	}

	return conversationID, messageID, nil
}

func formatMessageName(conversationID string, messageID string) string {
	return resourcename.Sprint(messageResourcePattern, conversationID, messageID)
}
