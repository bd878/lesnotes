import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'
import type { Message } from '../api/models'
import type { FileWithMime } from '../types'

export default class MessageEditFormBuilder implements Builder {
	private filesList?: { files: FileWithMime[] }
	private message?: Message
	private cancelHref?: string
	private redirectUrl?: string

	constructor(private readonly href: Href, private readonly translate: Translate, private readonly domain: string) {}

	scripts = ["/pages/messageEdit/messageEditScript.js"]

	addFilesList(files: FileWithMime[]) {
		this.filesList = { files }
		return this
	}

	addMessage(message: Message) {
		this.message = message
		return this
	}

	addCancelHref(href: string) {
		this.cancelHref = href
		return this
	}

	addRedirectUrl(redirectUrl: string) {
		this.redirectUrl = redirectUrl
		return this
	}

	build() {
		const cancelHref = this.cancelHref
		return {
			hasFiles: this.filesList != undefined,
			message: this.message,
			filesSummary: this.translate("filesSummary"),
			cancelEditHref: cancelHref || this.href(`/messages/${this.message.ID}`),
			redirectUrl: this.redirectUrl,
			namePlaceholder: this.translate("namePlaceholder"),
			titlePlaceholder: this.translate("titlePlaceholder"),
			textPlaceholder: this.translate("textPlaceholder"),
			updateButton: this.translate("updateButton"),
			cancelButton: this.translate("cancelButton"),
			updateAction: this.href("/message/update"),
			domain: this.domain,

			filesList: this.filesList,
		}
	}
}
