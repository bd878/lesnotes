import type { Builder, Href, Translate } from './builder'
import type { Message } from '../api/models'
import type { FileWithMime } from '../types'

import messageHref from '../utils/messageHref'

export default class MessageEditFormBuilder implements Builder {
	private filesList?: { files: FileWithMime[] }
	private message?: Message
	private parentName?: string

	constructor(private readonly href: Href, private readonly translate: Translate, private readonly domain: string) {}

	addFilesList(files: FileWithMime[]) {
		this.filesList = { files }

		return this
	}

	addMessage(message: Message) {
		this.message = message

		return this
	}

	addParentName(parentName = "") {
		this.parentName = parentName

		return this
	}

	build() {
		const path = messageHref(this.message.ID, this.message.name, this.parentName)

		return {
			message: this.message,
			filesSummary: this.translate("filesSummary"),
			cancelEditHref: this.href(path),
			publicHref: messageHref(this.message.ID, this.message.name, ""),
			parentName: this.parentName,
			namePlaceholder: this.translate("namePlaceholder"),
			titlePlaceholder: this.translate("titlePlaceholder"),
			textPlaceholder: this.translate("textPlaceholder"),
			updateButton: this.translate("updateButton"),
			saving: this.translate("saving"),
			cancelButton: this.translate("cancelButton"),
			updateAction: this.href("/message/update"),
			domain: this.domain,

			filesList: this.filesList,
		}
	}
}
