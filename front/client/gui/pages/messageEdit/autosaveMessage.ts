import updateMessageForm from '../../../api/updateMessageForm'
import messageHref from '../../../utils/messageHref'
import debounce from '../../scripts/debounce'
import submitMessage from './onFormSubmit'

export default class AutosaveMessage {
	private pending = false
	private isSaving = false
	private readonly debouncedSave = debounce(() => this.save(), 5000)

	constructor(
		private readonly elems,
		private readonly originalFileIDs: number[],
	) {}

	onInput = (e: Event) => {
		if (e.target !== this.elems.filesInputElem) {
			this.pending = false
			this.debouncedSave()
		}
	}

	onSubmit = async (e: Event) => {
		e.preventDefault()

		if (this.isSaving) {
			return
		}

		this.debouncedSave.cancel()
		this.setSaving(true)

		try {
			if (await submitMessage(this.elems)) {
				this.debouncedSave.cancel()
				window.addEventListener("pageshow", () => this.setSaving(false), { once: true })
				return
			}
		} catch (error) {
			console.error(error)
		}

		this.finishSaving()
	}

	private async save() {
		if (this.isSaving) {
			this.pending = true
			return
		}

		this.pending = false
		this.setSaving(true)

		try {
			const fields = this.elems.messageEditFormElem.elements
			const id = (fields.namedItem("id") || this.elems.input).value
			const name = (fields.namedItem("name") || this.elems.input).value
			const title = (fields.namedItem("title") || this.elems.input).value
			const text = (fields.namedItem("text") || this.elems.textarea).value

			const result = await updateMessageForm(id, text, title, name, this.originalFileIDs)
			if (result.error.error) {
				console.error(result.error)
			} else {
				this.updateLinks(Number(id), name)
			}
		} catch (error) {
			console.error(error)
		} finally {
			this.finishSaving()
		}
	}

	private updateLinks(id: number, name: string) {
		const fields = this.elems.messageEditFormElem.elements
		const parentName = fields.namedItem("parentName")?.value

		this.elems.publicMessageLinkElem.href = messageHref(id, name, "")

		if (parentName === undefined) {
			return
		}

		const path = messageHref(id, name, parentName)
		this.elems.cancelEditElem.href = path + location.search

		if (location.pathname !== path + "/edit") {
			history.replaceState(history.state, "", path + "/edit" + location.search + location.hash)
		}
	}

	private finishSaving() {
		this.setSaving(false)

		// The debounce expired while the previous request was in flight.
		if (this.pending) {
			this.save()
		}
	}

	private setSaving(saving: boolean) {
		this.isSaving = saving
		this.elems.saveButtonElem.disabled = saving
		this.elems.savingElem.hidden = !saving
	}
}
