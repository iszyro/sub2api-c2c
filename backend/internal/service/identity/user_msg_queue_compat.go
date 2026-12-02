package identity

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	messagequeue "github.com/Wei-Shaw/sub2api/internal/service/messagequeue"
)

type UserMsgQueueCache = messagequeue.UserMsgQueueCache

type QueueLockResult = messagequeue.QueueLockResult

type UserMessageQueueService = messagequeue.UserMessageQueueService

func NewUserMessageQueueService(cache UserMsgQueueCache, rpmCache svc_contracts.RPMCache, cfg *config.UserMessageQueueConfig) *UserMessageQueueService {
	return messagequeue.NewUserMessageQueueService(cache, rpmCache, cfg)
}

func IsRealUserMessage(parsed *svc_contracts.ParsedRequest) bool {
	return messagequeue.IsRealUserMessage(parsed)
}
