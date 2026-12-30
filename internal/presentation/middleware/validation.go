package middleware

import (
	"errors"

	v1 "github.com/velonyapp/conversation/gen/api/v1"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"go.einride.tech/aip/fieldbehavior"
	"google.golang.org/protobuf/proto"
)

type Validation middleware.Middleware

func NewValidation() Validation {
	return Validation(
		validate.Validator(func(req any) error {
			switch r := req.(type) {
			case *v1.UpdateConversationRequest:
				if r.Conversation == nil {
					return fieldbehavior.ValidateRequiredFields(r)
				}
				return fieldbehavior.ValidateRequiredFieldsWithMask(r.Conversation, r.UpdateMask)

			case *v1.UpdateMessageRequest:
				if r.Message == nil {
					return fieldbehavior.ValidateRequiredFields(r)
				}
				return fieldbehavior.ValidateRequiredFieldsWithMask(r.Message, r.UpdateMask)

			case *v1.LookupConversationUsersRequest:
				if err := fieldbehavior.ValidateRequiredFields(r); err != nil {
					return err
				}
				if len(r.Names) == 0 && len(r.Users) == 0 {
					return errors.New("at least one of names or users must be specified")
				}
				return nil

			case *v1.LookupConversationAgentsRequest:
				if err := fieldbehavior.ValidateRequiredFields(r); err != nil {
					return err
				}
				if len(r.Names) == 0 && len(r.Agents) == 0 {
					return errors.New("at least one of names or agents must be specified")
				}
				return nil

			case proto.Message:
				return fieldbehavior.ValidateRequiredFields(r)

			default:
				return nil
			}
		}),
	)
}

func (m Validation) Middleware() middleware.Middleware {
	return middleware.Middleware(m)
}
