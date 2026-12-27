package machine

type RequestType uint16

const (
	AppendMessageRequest RequestType = iota
	UpdateMessageRequest
	DeleteMessageRequest
	PublishMessagesRequest
	PrivateMessagesRequest
)

// Keep the existing Raft command numbers. Values 5 through 10 are retired.
const (
	AppendFileRequest RequestType = 11 + iota
	DeleteFilesRequest
	PublishFilesRequest
	PrivateFilesRequest
	AppendTranslationRequest
	DeleteTranslationRequest
	UpdateTranslationRequest
	ChangeMessageParentRequest
)
