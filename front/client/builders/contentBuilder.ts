import type { Builder } from './builder'

export default class ContentBuilder implements Builder {
	private messageEditForm?: object
	private messageView?: object
	private newMessageForm?: object
	private nestedMessageView?: object
	private messagePath?: object
	private header?: object
	private messagesTree?: object
	private messageFeatures?: object
	private controlPanel?: object
	private messageHeader?: object

	addMessagesTree(tree: Builder) {
		this.messagesTree = tree.build()

		return this
	}

	addMessageHeader(header: Builder) {
		this.messageHeader = header.build()

		return this
	}

	addMessageFeatures(features: Builder) {
		this.messageFeatures = features.build()

		return this
	}

	addMessageView(view: Builder) {
		this.messageView = view.build()

		return this
	}

	addNewMessageForm(form: Builder) {
		this.newMessageForm = form.build()

		return this
	}

	addMessageEditForm(form: Builder) {
		this.messageEditForm = form.build()

		return this
	}

	addNestedMessageView(view: Builder) {
		this.nestedMessageView = view.build()

		return this
	}

	addControlPanel(panel: Builder) {
		this.controlPanel = panel.build()

		return this
	}

	addHeader(header: Builder) {
		this.header = header.build()

		return this
	}

	addMessagePath(messagePath: Builder) {
		this.messagePath = messagePath.build()

		return this
	}

	build() {
		return {
			hasFeatures: this.messageFeatures != undefined,
			hasMessage: this.messageView != undefined
						|| this.messageEditForm != undefined
						|| this.newMessageForm != undefined,
			hasMessagesTree: this.messagesTree != undefined,

			messagePath: this.messagePath,
			messageEditForm: this.messageEditForm,
			messageView: this.messageView,
			nestedMessageView: this.nestedMessageView,
			header: this.header,
			messageFeatures: this.messageFeatures,
			newMessageForm: this.newMessageForm,
			messagesTree: this.messagesTree,
			controlPanel: this.controlPanel,
			messageHeader: this.messageHeader,
		}
	}
}
