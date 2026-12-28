package machine

type RequestType uint16

const (
	AppendMessageRequest RequestType = iota
	UpdateMessageRequest
	DeleteMessageRequest
	PublishMessagesRequest
	PrivateMessagesRequest
	AppendFileRequest
	DeleteFilesRequest
	PublishFilesRequest
	PrivateFilesRequest
	AppendTranslationRequest
	DeleteTranslationRequest
	UpdateTranslationRequest
	ChangeMessageParentRequest
)
