import type { Builder, Href, Translate } from './builder'
import type { MessagesList } from '../api/models'
import type { FileWithMime, TreePage } from '../types'

export default class NewMessageBuilder implements Builder {
	private filesList?: { files: FileWithMime[] }
	private messageID = 0
	private messageName = ""
	private redirectUrl = ""
	private page?: Record<string, string>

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

	addTreePage(tree: MessagesList | undefined, leaves: TreePage[]) {
		if (tree) {
			// Include the new first note through the last note currently visible.
			this.page = { [tree.parentID]: `0,0,${tree.offset + tree.count + 1}` }
		} else {
			// The mobile new message form skips loading the tree, so use the URL
			// to recover the requested list size before adding the new note.
			const page = leaves.find(page => page.id === this.messageID)
			if (page) {
				const count = page.before + page.after + (page.anchor ? 1 : 0)
				this.page = { [page.id]: `0,0,${count + 1}` }
			}
		}

		return this
	}

	addRedirectUrl(redirectUrl: string) {
		this.redirectUrl = redirectUrl
		return this
	}

	build() {
		return {
			filesSummary: this.translate("filesSummary"),
			titlePlaceholder: this.translate("titlePlaceholder"),
			textPlaceholder: this.translate("textPlaceholder"),
			sendButton: this.translate("sendButton"),
			sendAction: this.href("/message/send", this.page),
			messageID: this.messageID,
			messageName: this.messageName,
			redirectUrl: this.redirectUrl ? this.href(this.redirectUrl, this.page) : "",

			filesList: this.filesList,
		}
	}
}
