import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'
import type { FileWithMime } from '../types'

export default class NewMessageBuilder implements Builder {
	private filesList?: { files: FileWithMime[] }
	private messageID = 0
	private messageName = ""
	private redirectUrl = ""

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addFilesList(files: FileWithMime[]) {
		this.filesList = {
			files,
		}
		return this
	}

	addMessageID(messageID: number) {
		this.messageID = messageID
		return this
	}

	addMessageName(name: string) {
		this.messageName = name
		return this
	}

	addRedirectUrl(redirectUrl: string) {
		this.redirectUrl = redirectUrl
		return this
	}

	build() {
		return {
			hasFiles: this.filesList != undefined,
			filesSummary: this.translate("filesSummary"),
			titlePlaceholder: this.translate("titlePlaceholder"),
			textPlaceholder: this.translate("textPlaceholder"),
			sendButton: this.translate("sendButton"),
			sendAction: this.href("/message/send"),
			messageID: this.messageID,
			messageName: this.messageName,
			redirectUrl: this.redirectUrl,

			filesList: this.filesList,
		}
	}
}
