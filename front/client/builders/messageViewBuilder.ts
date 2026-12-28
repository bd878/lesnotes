import type { Builder } from './builder'
import type { Href } from '../utils/href'
import type { Message } from '../api/models'

export default class MessageViewBuilder implements Builder {
	private isAuthed = false
	private message?: Message
	private redirectUrl = ""
	private deleteRedirectUrl = ""
	private editHref = ""

	constructor(private readonly href: Href, private readonly domain: string) {}

	addRedirectUrl(redirectUrl: string) {
		this.redirectUrl = redirectUrl
		return this
	}

	addDeleteRedirectUrl(deleteRedirectUrl: string) {
		this.deleteRedirectUrl = deleteRedirectUrl
		return this
	}

	addMessage(message: Message, isAuthed: boolean) {
		this.isAuthed = isAuthed
		this.message = message
		return this
	}

	addMessageEditHref(href: string) {
		this.editHref = href
		return this
	}

	build() {
		const editHref = this.editHref
		return {
			isAuthed: this.isAuthed,
			message: this.message,
			editHref: editHref || this.href(`/messages/${this.message.ID}/edit`),
			deleteAction: this.href("/message/delete"),
			publishAction: this.href("/message/publish"),
			privateAction: this.href("/message/private"),
			redirectUrl: this.redirectUrl || this.href(),
			deleteRedirectUrl: this.deleteRedirectUrl,
			domain: this.domain,
		}
	}
}
