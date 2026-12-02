package identity

import (
	userattributes "github.com/Wei-Shaw/sub2api/internal/service/userattributes"
)

var ErrAttributeDefinitionNotFound = userattributes.ErrAttributeDefinitionNotFound

var ErrAttributeKeyExists = userattributes.ErrAttributeKeyExists

var ErrInvalidAttributeType = userattributes.ErrInvalidAttributeType

var ErrAttributeValidationFailed = userattributes.ErrAttributeValidationFailed

type UserAttributeType = userattributes.UserAttributeType

const AttributeTypeText = userattributes.AttributeTypeText

const AttributeTypeTextarea = userattributes.AttributeTypeTextarea

const AttributeTypeNumber = userattributes.AttributeTypeNumber

const AttributeTypeEmail = userattributes.AttributeTypeEmail

const AttributeTypeURL = userattributes.AttributeTypeURL

const AttributeTypeDate = userattributes.AttributeTypeDate

const AttributeTypeSelect = userattributes.AttributeTypeSelect

const AttributeTypeMultiSelect = userattributes.AttributeTypeMultiSelect

type UserAttributeOption = userattributes.UserAttributeOption

type UserAttributeValidation = userattributes.UserAttributeValidation

type UserAttributeDefinition = userattributes.UserAttributeDefinition

type UserAttributeValue = userattributes.UserAttributeValue

type CreateAttributeDefinitionInput = userattributes.CreateAttributeDefinitionInput

type UpdateAttributeDefinitionInput = userattributes.UpdateAttributeDefinitionInput

type UpdateUserAttributeInput = userattributes.UpdateUserAttributeInput

type UserAttributeDefinitionRepository = userattributes.UserAttributeDefinitionRepository

type UserAttributeValueRepository = userattributes.UserAttributeValueRepository

type UserAttributeService = userattributes.UserAttributeService

func NewUserAttributeService(
	defRepo UserAttributeDefinitionRepository,
	valueRepo UserAttributeValueRepository,
) *UserAttributeService {
	return userattributes.NewUserAttributeService(defRepo, valueRepo)
}
