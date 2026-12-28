import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'

export default class MessageNavigationBuilder implements Builder {
	private attachments = false
	private comments = false
	private translations = false

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	addAttachments() {
		this.attachments = true
		return this
	}

	addComments() {
		this.comments = true
		return this
	}

	addTranslations() {
		this.translations = true
		return this
	}

	build() {
		return {
			isAttachments: this.attachments,
			isComments: this.comments,
			isTranslations: this.translations,
			attachments: this.translate("attachments"),
			comments: this.translate("comments"),
			translations: this.translate("translations"),
			attachmentsHref: this.href("", { nav: "files", trans: null }),
			commentsHref: this.href("", { nav: "comments", trans: null }),
			translationsHref: this.href("", { nav: "trans", trans: null }),
		}
	}
}
