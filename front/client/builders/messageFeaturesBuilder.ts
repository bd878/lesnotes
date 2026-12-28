import type { Builder, Translate } from './builder'
import type { Href } from '../utils/href'
import type { Comment } from '../api/models'
import type { FileWithMime } from '../types'

export default class MessageFeaturesBuilder implements Builder {
	private navigation?: object
	private comments?: object
	private commentsList?: { comments: Comment[] }
	private newComment?: { commentPlaceholder: string, newComment: string, redirectUrl: string, message: number | string, sendAction: string }
	private filesView?: { files: (FileWithMime & { imgSrc: string, fileHref: string })[] }
	private translations?: object

	constructor(private readonly href: Href, private readonly translate: Translate) {}

	hasFeatures() {
		return this.comments != undefined || this.filesView != undefined || this.translations != undefined
	}

	addNavigation(nav: Builder) {
		this.navigation = nav.build()
		return this
	}

	addTranslations(translations: Builder) {
		this.translations = translations.build()
		return this
	}

	addCommentsList(comments: Comment[]) {
		this.commentsList = {
			comments: comments,
		}
		return this
	}

	addNewComment(message: number | string) {
		this.newComment = {
			commentPlaceholder: this.translate("commentPlaceholder"),
			newComment: this.translate("newComment"),
			redirectUrl: this.href(),
			message: message,
			sendAction: this.href("/comment/send"),
		}
		return this
	}

	addComments(message: number | string, comments: Comment[]) {
		this.addNewComment(message)
		this.addCommentsList(comments)

		this.comments = {
			commentsList: this.commentsList,
			newComment: this.newComment,
		}
		return this
	}

	addFilesView(files: FileWithMime[]) {
		this.filesView = {
			files: files.map(file => ({
				...file,
				imgSrc: `/files/v1/read/${file.ID}`,
				fileHref: `/files/v1/download?id=${file.ID}`,
			})),
		}

		return this
	}

	build() {
		return {
			translations: this.translations,
			navigation: this.navigation,
			filesView: this.filesView,
			comments: this.comments,
		}
	}
}
