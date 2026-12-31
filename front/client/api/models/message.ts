import type {File} from './file'
import type {Paging} from './paging'
import type {TranslationPreview} from './translationPreview'

import paging, {EmptyPaging} from './paging'
import file from './file';
import translationPreview from './translationPreview';
import * as is from '../../third_party/is'

const ns_in_ms = 10**6

export interface MessagesList extends Paging {
	anchor?: number
	messages: Message[]
	name: string
	parentID: number
}

export interface Message {
	ID:            number;
	createdAt:     string;
	updatedAt:     string;
	userID:        number;
	text:          string;
	name:          string;
	title:         string;
	count:         number;
	files:         File[];
	parentMessage: Identity;
	highlight:     boolean;
	translations:  TranslationPreview[];
	messages:      MessagesList;
	private:       boolean;
}

export interface Identity {
	id: number;
	title: string;
	name: string;
	private: boolean;
}

const EmptyMessagesList: MessagesList = Object.freeze({
	...EmptyPaging,
	name: "",
	parentID: 0,
	messages: [],
})

Object.freeze(EmptyMessagesList.messages)

const EmptyIdentity: Identity = Object.freeze({
	id: 0,
	name: "",
	title: "",
	private: true,
})

const EmptyMessage: Message = Object.freeze({
	ID: 0,
	createdAt: "",
	updatedAt: "",
	userID: 0,
	text: "",
	title: "",
	count: 0,
	name: "",
	files:  [],
	highlight: false,
	parentMessage: EmptyIdentity,
	translations: [],
	messages: EmptyMessagesList,
	private: true,
})

Object.freeze(EmptyMessage.files)
Object.freeze(EmptyMessage.translations)

function mapMessagesListFromProto(list?: any): MessagesList {
	if (!list) {
		return EmptyMessagesList
	}

	const res = {
		...paging(list),
		anchor: list.anchor,
		name: list.name,
		parentID: list.id,
		messages: list.messages.map(mapMessageFromProto),
	}

	return res
}

function mapIdentityFromProto(identity?: any): Identity {
	if (!identity) {
		return EmptyIdentity
	}

	return {
		id: identity.id,
		name: identity.name,
		title: identity.title,
		private: identity.private,
	}
}

export default function mapMessageFromProto(message?: any): Message {
	if (!message) {
		return EmptyMessage
	}

	const res = {
		ID:          message.id,
		createdAt:   message.createdAt,
		updatedAt:   message.updatedAt,
		userID:      message.user_id,
		text:        message.text,
		name:        message.name,
		title:       message.title,
		count:       message.count,
		highlight:   message.highlight,
		parentMessage: mapIdentityFromProto(message.parent_message),
		private:     Boolean(message.private),
		messages:    EmptyMessagesList,
		files:       [],
		translations: [],
	}

	if (is.array(message.files)) {
		res.files = message.files.map(file)
	}

	if (is.array(message.translations)) {
		res.translations = message.translations.map(translationPreview)
	}

	if (is.notEmpty(message.messages)) {
		res.messages = mapMessagesListFromProto(message.messages)
	}

	return res
}

export { mapMessagesListFromProto as messagesList }
export { EmptyMessage }
export { EmptyMessagesList }
